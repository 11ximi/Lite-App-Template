package framework

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/11ximi/Lite-Kit/appkit"
	"github.com/11ximi/Lite-Kit/uikit"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

const routeSettings = "settings"

// Host orchestrates the desktop window, feature modules, command palette,
// system tray, persistent settings, and signed auto-updater.
type Host struct {
	meta     Metadata
	rt       *appkit.Runtime[CoreSettings]
	updater  *appkit.UpdateManager
	features []Feature
	byID     map[string]Feature

	win        *mygo.Window
	uiCtx      *ui.Context
	tray       *mygo.Tray
	quitting   bool
	postMu     sync.Mutex
	pending    []func()
	route      *ui.Signal[string]
	palette   *command.State
	autoUpd   *ui.Signal[bool]
	closeTray *ui.Signal[bool]
	updState  *ui.Signal[appkit.UpdateState]
	statusText *ui.Signal[string]
}

// NewHost builds a Host from an initialized appkit.Runtime and a slice of
// Feature modules. Pass a custom UpdateBackend in tests; pass nil in production.
func NewHost(meta Metadata, rt *appkit.Runtime[CoreSettings], features []Feature, backend appkit.UpdateBackend) *Host {
	if meta.AppName == "" {
		meta.AppName = "Lite App"
	}
	if meta.Width <= 0 {
		meta.Width = 1000
	}
	if meta.Height <= 0 {
		meta.Height = 680
	}
	if meta.MinWidth <= 0 {
		meta.MinWidth = 680
	}
	if meta.MinHeight <= 0 {
		meta.MinHeight = 460
	}

	byID := make(map[string]Feature, len(features))
	initialRoute := routeSettings
	for i, f := range features {
		byID[f.ID()] = f
		if i == 0 {
			initialRoute = f.ID()
		}
	}

	cfg := rt.Config.Get()
	pal := command.NewState()
	pal.Placeholder = "Type a command or jump to a page…"

	h := &Host{
		meta:       meta,
		rt:         rt,
		features:   features,
		byID:       byID,
		route:      ui.NewSignal(initialRoute),
		palette:    pal,
		autoUpd:    ui.NewSignal(cfg.AutoUpdate),
		closeTray:  ui.NewSignal(cfg.CloseToTray),
		updState:   ui.NewSignal(appkit.UpdateState{}),
		statusText: ui.NewSignal(meta.AppName + " · Ready"),
	}

	h.updater = appkit.NewUpdateManager(appkit.UpdateOptions{
		AppName:     meta.AppName,
		AutoEnabled: func() bool { return h.rt.Config.Get().AutoUpdate },
		Backend:     backend,
		Logger:      rt.Logger.Logger,
		OnChange: func(st appkit.UpdateState) {
			h.post(func() {
				h.updState.Set(st)
				h.refreshTrayMenu()
			})
		},
		OnNotice: func(msg string, _ bool) {
			h.Toast(msg)
		},
		BeforeRelaunch: func() {
			h.quitting = true
			_ = h.rt.Config.Save(CoreSettings{
				AutoUpdate:  h.autoUpd.Get(),
				CloseToTray: h.closeTray.Get(),
			})
		},
	})

	return h
}

// Run boots the desktop runtime, opens the native MyGo window, attaches the
// system tray, starts background update checks, and runs the event loop.
func Run(meta Metadata, features []Feature) error {
	rt, err := appkit.Bootstrap(appkit.BootstrapOptions[CoreSettings]{
		AppID:          meta.Slug,
		Defaults:       defaultCoreSettings,
		LogLevel:       slog.LevelInfo,
		SingleInstance: true,
	})
	if errors.Is(err, appkit.ErrAlreadyRunning) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("bootstrap %s: %w", meta.Slug, err)
	}
	defer func() { _ = rt.Close() }()

	h := NewHost(meta, rt, features, nil)
	mygo.App.WhenReady(func() {
		h.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     h.meta.AppName,
			Width:     h.meta.Width,
			Height:    h.meta.Height,
			MinWidth:  h.meta.MinWidth,
			MinHeight: h.meta.MinHeight,
			Content:   ui.View(h.View),
		})
		h.win.OnClose(func(e *mygo.CloseEvent) {
			if !h.quitting && h.meta.EnableTray && h.closeTray.Get() {
				e.PreventDefault()
				h.win.Hide()
			}
		})
		if h.meta.EnableTray {
			h.setupTray()
		}
		h.updater.Start()
	})
	defer h.updater.Stop()
	return mygo.App.Run()
}

// StartUpdater starts background update checks (exposed for headless tests).
func (h *Host) StartUpdater() { h.updater.Start() }

// StopUpdater stops background update checks cleanly.
func (h *Host) StopUpdater() { h.updater.Stop() }

// Route returns the active route ID.
func (h *Host) Route() string { return h.route.Get() }

// View builds the reactive Native UI tree once.
func (h *Host) View() {
	h.uiCtx = ui.Current()

	// Persist framework settings automatically when toggled.
	ui.Watch(h.autoUpd.Get, func(on, _ bool) {
		_, _ = h.rt.Config.Update(func(c *CoreSettings) { c.AutoUpdate = on })
	})
	ui.Watch(h.closeTray.Get, func(on, _ bool) {
		_, _ = h.rt.Config.Update(func(c *CoreSettings) { c.CloseToTray = on })
	})

	// Global keyboard shortcuts: Cmd/Ctrl+K opens Command Palette, Cmd/Ctrl+, opens Settings.
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		h.palette.Open.Set(!h.palette.Open.Get())
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		h.Navigate(routeSettings)
	})

	// Build sidebar sections dynamically from registered Feature modules.
	sections := h.buildNavSections()

	uikit.Shell(uikit.ShellOptions{
		Selected: h.route,
		Sections: sections,
		Footer: func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(uikit.SpaceSM),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Button("Commands (Ctrl+K)").Style(s.Width(s.Fill)).OnClick(func() {
					h.OpenCommandPalette()
				})
			})
		},
		Content: func(route string) {
			if route == routeSettings {
				h.settingsView()
				return
			}
			if feat, ok := h.byID[route]; ok {
				feat.View(h)
				return
			}
			ui.Column().Style(uikit.StyleContentColumn).Children(func() {
				ui.Text("Page not found: " + route).Style(uikit.StyleMuted)
			})
		},
		StatusBar: func() {
			ui.Text(h.statusText).Style(uikit.StyleMuted)
			ui.Spacer()
			ui.Show(func() bool {
				return h.updState.Get().Phase == appkit.PhaseReady
			}, func() {
				ui.Link(func() string {
					return fmt.Sprintf("Update %s ready — Restart", h.updState.Get().NextVersion)
				}, "").OnClick(func() {
					h.updater.Relaunch()
				})
			}, func() {
				ui.Text(func() string {
					if v := h.updState.Get().CurrentVersion; v != "" {
						return "v" + strings.TrimPrefix(v, "v")
					}
					return ""
				}).Style(uikit.StyleMuted)
			})
		},
	})

	// Global searchable Command Palette aggregating framework + feature commands.
	actions := h.collectCommands()
	items := make([]command.Item, len(actions))
	actionMap := make(map[string]func(), len(actions))
	for i, a := range actions {
		items[i] = a.Item
		actionMap[a.Item.ID] = a.Run
	}
	command.Palette(h.palette, items, func(id string) {
		if fn, ok := actionMap[id]; ok && fn != nil {
			fn()
		}
	})
}

func (h *Host) buildNavSections() []uikit.NavSection {
	order := []string{}
	grouped := map[string][]uikit.NavItem{}
	defaultSec := h.meta.AppName

	for _, f := range h.features {
		sec := defaultSec
		if sf, ok := f.(SectionedFeature); ok && strings.TrimSpace(sf.Section()) != "" {
			sec = sf.Section()
		}
		if _, exists := grouped[sec]; !exists {
			order = append(order, sec)
		}
		item := uikit.NavItem{
			ID:    f.ID(),
			Label: f.Title(),
			Icon:  f.Icon(),
		}
		if bf, ok := f.(BadgeFeature); ok {
			item.Badge = bf.Badge
		}
		grouped[sec] = append(grouped[sec], item)
	}

	sections := make([]uikit.NavSection, 0, len(order)+1)
	for _, title := range order {
		sections = append(sections, uikit.NavSection{
			Title: title,
			Items: grouped[title],
		})
	}
	sections = append(sections, uikit.NavSection{
		Title: "System",
		Items: []uikit.NavItem{
			{ID: routeSettings, Label: "Settings", Icon: uikit.Icons.Settings()},
		},
	})
	return sections
}

func (h *Host) collectCommands() []CommandAction {
	var out []CommandAction
	for _, f := range h.features {
		feat := f
		out = append(out, CommandAction{
			Item: command.Item{
				ID:       "nav." + feat.ID(),
				Title:    "Go to " + feat.Title(),
				Detail:   "Navigation",
				Keywords: feat.ID() + " " + feat.Title(),
			},
			Run: func() { h.Navigate(feat.ID()) },
		})
		if cp, ok := feat.(CommandProvider); ok {
			out = append(out, cp.Commands(h)...)
		}
	}

	out = append(out,
		CommandAction{
			Item: command.Item{
				ID:       "sys.settings",
				Title:    "Open Settings",
				Detail:   "System",
				Keywords: "preferences config options",
			},
			Run: func() { h.Navigate(routeSettings) },
		},
		CommandAction{
			Item: command.Item{
				ID:       "sys.check-updates",
				Title:    "Check for Updates",
				Detail:   "System",
				Keywords: "upgrade version release",
			},
			Run: func() {
				if h.updState.Get().Phase == appkit.PhaseReady {
					h.updater.Relaunch()
					return
				}
				h.updater.CheckNow(true)
			},
		},
	)
	return out
}

func (h *Host) settingsView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(uikit.StyleContentColumn).Children(func() {
			ui.Text("Settings").Style(uikit.StylePageTitle)

			if h.meta.EnableTray {
				uikit.SettingsSection("General", "Window and background behavior.", func() {
					ui.Field("Close button", func() {
						ui.Switch(h.closeTray, "Minimize to system tray instead of quitting")
					})
				})
			}

			uikit.UpdateCard(h.updState, uikit.UpdateCardOptions{
				AppName:    h.meta.AppName,
				AutoUpdate: h.autoUpd,
				OnCheckNow: func() { h.updater.CheckNow(true) },
				OnRelaunch: func() { h.updater.Relaunch() },
			})

			// Render feature-owned settings cards automatically.
			for _, f := range h.features {
				if sp, ok := f.(SettingsProvider); ok {
					sp.SettingsView(h)
				}
			}

			uikit.AboutSection(uikit.AboutInfo{
				AppName: h.meta.AppName,
				Version: h.updState.Peek().CurrentVersion,
				Summary: h.meta.Summary,
				RepoURL: h.meta.RepoURL,
			})

			// Bottom breathing room so viewport toasts never cover the final card.
			ui.Box().Style(s.Height(uikit.SpaceXL))
		})
	})
}

// DrainPosts executes all background UI updates queued while running headlessly
// in tests (where no native mygo.Window exists). Call from the test goroutine.
func (h *Host) DrainPosts() int {
	h.postMu.Lock()
	batch := h.pending
	h.pending = nil
	h.postMu.Unlock()
	for _, fn := range batch {
		fn()
	}
	return len(batch)
}

func (h *Host) post(fn func()) {
	if h.win != nil {
		h.win.Update(fn)
		return
	}
	h.postMu.Lock()
	h.pending = append(h.pending, fn)
	h.postMu.Unlock()
}
