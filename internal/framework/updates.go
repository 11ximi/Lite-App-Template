package framework

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/11ximi/Lite-Kit/appkit"
)

// Update policies persisted in CoreSettings.
const (
	UpdatePolicyAutoRestart = "auto_restart" // check, install, then restart automatically
	UpdatePolicyAutoNotify  = "auto_notify"  // check, install, then prompt to restart
	UpdatePolicyCheckOnly   = "check_only"   // check only; download on explicit request
	UpdatePolicyManual      = "manual"       // no automatic checks; manual check installs
)

// UpdatePhase describes the lifecycle stage of the template's updater.
type UpdatePhase uint8

const (
	UpdIdle UpdatePhase = iota
	UpdChecking
	UpdAvailable
	UpdDownloading
	UpdReady
	UpdError
	UpdUnsupported
)

// UpdateState is a UI-friendly snapshot of updater status.
type UpdateState struct {
	Phase          UpdatePhase
	Supported      bool
	CurrentVersion string
	NextVersion    string
	Progress       float64
	Err            string
	RolledBackFrom string
}

type updateController struct {
	appName        string
	backend        appkit.UpdateBackend
	logger         *slog.Logger
	policy         func() string
	tr             func(key string, args ...any) string
	onChange       func(UpdateState)
	onNotice       func(msg string, isErr bool)
	beforeRelaunch func()

	firstCheck time.Duration
	interval   time.Duration
	timeout    time.Duration

	mu      sync.Mutex
	state   UpdateState
	pending appkit.PendingUpdate
	cancel  context.CancelFunc
	started bool
}

func newUpdateController(opts struct {
	appName        string
	backend        appkit.UpdateBackend
	logger         *slog.Logger
	policy         func() string
	tr             func(key string, args ...any) string
	onChange       func(UpdateState)
	onNotice       func(msg string, isErr bool)
	beforeRelaunch func()
}) *updateController {
	backend := opts.backend
	if backend == nil {
		backend = appkit.MyGoUpdateBackend{}
	}
	return &updateController{
		appName:        opts.appName,
		backend:        backend,
		logger:         opts.logger,
		policy:         opts.policy,
		tr:             opts.tr,
		onChange:       opts.onChange,
		onNotice:       opts.onNotice,
		beforeRelaunch: opts.beforeRelaunch,
		firstCheck:     15 * time.Second,
		interval:       6 * time.Hour,
		timeout:        2 * time.Minute,
		state: UpdateState{
			Phase:          UpdIdle,
			CurrentVersion: backend.CurrentVersion(),
		},
	}
}

func (c *updateController) State() UpdateState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *updateController) Start() {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()
		return
	}
	c.started = true
	c.state.CurrentVersion = c.backend.CurrentVersion()
	c.state.RolledBackFrom = c.backend.RolledBack()
	if !c.backend.Enabled() {
		c.state.Supported = false
		c.state.Phase = UpdUnsupported
		snap := c.state
		c.mu.Unlock()
		c.emitChange(snap)
		return
	}
	c.state.Supported = true
	c.state.Phase = UpdIdle
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	snap := c.state
	c.mu.Unlock()
	c.backend.SetPrereleases(false)
	c.emitChange(snap)
	go c.loop(ctx)
}

func (c *updateController) Stop() {
	c.mu.Lock()
	cancel := c.cancel
	c.cancel = nil
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (c *updateController) loop(ctx context.Context) {
	timer := time.NewTimer(c.firstCheck)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if c.policy() != UpdatePolicyManual {
				c.CheckNow(false)
			}
			timer.Reset(c.interval)
		}
	}
}

// CheckNow starts an immediate update check. manual is true for user-initiated
// checks (which produce toast feedback). In manual policy, a manual check also
// installs a discovered update; check_only never downloads implicitly.
func (c *updateController) CheckNow(manual bool) {
	c.mu.Lock()
	if !c.state.Supported {
		c.mu.Unlock()
		return
	}
	switch c.state.Phase {
	case UpdChecking, UpdDownloading, UpdReady:
		c.mu.Unlock()
		return
	}
	c.state.Phase = UpdChecking
	c.state.Err = ""
	c.state.Progress = 0
	snap := c.state
	c.mu.Unlock()
	c.emitChange(snap)
	go c.runCheck(manual)
}

func (c *updateController) runCheck(manual bool) {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()
	up, err := c.backend.Check(ctx)
	if err != nil {
		if c.logger != nil {
			c.logger.Warn("checking for updates failed", "err", err)
		}
		msg := c.tr("updates.errorCheck")
		c.mu.Lock()
		c.state.Phase = UpdError
		c.state.Err = msg
		snap := c.state
		c.mu.Unlock()
		c.emitChange(snap)
		if manual {
			c.emitNotice(msg, true)
		}
		return
	}
	if up == nil {
		c.mu.Lock()
		c.state.Phase = UpdIdle
		c.state.NextVersion = ""
		cur := c.state.CurrentVersion
		c.pending = nil
		snap := c.state
		c.mu.Unlock()
		c.emitChange(snap)
		if manual {
			c.emitNotice(c.tr("updates.noticeUpToDate", c.appName, cur), false)
		}
		return
	}

	nextVer := up.Version()
	policy := c.policy()
	install := policy == UpdatePolicyAutoRestart || policy == UpdatePolicyAutoNotify || (policy == UpdatePolicyManual && manual)
	if !install {
		c.mu.Lock()
		c.pending = up
		c.state.Phase = UpdAvailable
		c.state.NextVersion = nextVer
		snap := c.state
		c.mu.Unlock()
		c.emitChange(snap)
		if manual || policy == UpdatePolicyCheckOnly {
			c.emitNotice(c.tr("updates.noticeAvailable", nextVer), false)
		}
		return
	}

	c.mu.Lock()
	c.state.Phase = UpdDownloading
	c.state.NextVersion = nextVer
	c.state.Progress = 0
	c.pending = up
	snap := c.state
	c.mu.Unlock()
	c.emitChange(snap)
	c.runInstall(up, manual)
}

// DownloadNow starts installing an update found by a check-only check.
func (c *updateController) DownloadNow() {
	c.mu.Lock()
	if c.state.Phase != UpdAvailable {
		c.mu.Unlock()
		return
	}
	up := c.pending
	if up == nil {
		c.mu.Unlock()
		c.CheckNow(false)
		return
	}
	c.state.Phase = UpdDownloading
	c.state.Progress = 0
	snap := c.state
	c.mu.Unlock()
	c.emitChange(snap)
	go c.runInstall(up, true)
}

func (c *updateController) runInstall(up appkit.PendingUpdate, manual bool) {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()
	var lastEmit time.Time
	err := up.Install(ctx, func(done, total int64) {
		if total <= 0 {
			return
		}
		p := float64(done) / float64(total)
		if p < 0 {
			p = 0
		}
		if p > 1 {
			p = 1
		}
		if time.Since(lastEmit) < 100*time.Millisecond && p < 1 {
			return
		}
		lastEmit = time.Now()
		c.mu.Lock()
		c.state.Progress = p
		snap := c.state
		c.mu.Unlock()
		c.emitChange(snap)
	})
	if err != nil {
		if c.logger != nil {
			c.logger.Warn("installing update failed", "version", up.Version(), "err", err)
		}
		msg := c.tr("updates.errorInstall")
		c.mu.Lock()
		c.state.Phase = UpdError
		c.state.Progress = 0
		c.state.Err = msg
		snap := c.state
		c.mu.Unlock()
		c.emitChange(snap)
		if manual {
			c.emitNotice(msg, true)
		}
		return
	}

	c.mu.Lock()
	c.state.Phase = UpdReady
	c.state.Progress = 1
	c.state.NextVersion = up.Version()
	c.state.Err = ""
	c.pending = nil
	snap := c.state
	c.mu.Unlock()
	c.emitChange(snap)
	if manual {
		c.emitNotice(c.tr("updates.noticeInstalled", c.appName, up.Version()), false)
	}
}

func (c *updateController) Relaunch() {
	if c.State().Phase != UpdReady {
		return
	}
	if c.beforeRelaunch != nil {
		c.beforeRelaunch()
	}
	c.backend.Relaunch()
}

// statusLine returns the localized Settings status text and error flag for st.
func (h *Host) updateStatusText(st UpdateState) (string, bool) {
	switch st.Phase {
	case UpdUnsupported:
		return h.T("updates.statusUnsupported"), false
	case UpdChecking:
		return h.T("updates.statusChecking"), false
	case UpdDownloading:
		return h.T("updates.statusDownloading", st.NextVersion, int(st.Progress*100+0.5)), false
	case UpdAvailable:
		return h.T("updates.statusAvailable", st.NextVersion), false
	case UpdReady:
		return h.T("updates.statusReady", st.NextVersion, h.meta.AppName), false
	case UpdError:
		if st.Err != "" {
			return st.Err, true
		}
		return h.T("updates.errorCheck"), true
	default:
		if st.RolledBackFrom != "" {
			return h.T("updates.statusRolledBack", st.RolledBackFrom, st.CurrentVersion), true
		}
		if st.CurrentVersion != "" {
			return h.meta.AppName + " " + st.CurrentVersion, false
		}
		return h.meta.AppName, false
	}
}

func (c *updateController) emitChange(s UpdateState) {
	if c.onChange != nil {
		c.onChange(s)
	}
}

func (c *updateController) emitNotice(msg string, isErr bool) {
	if c.onNotice != nil {
		c.onNotice(msg, isErr)
	}
}
