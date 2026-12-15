package framework_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/11ximi/Lite-App-Template/internal/app"
	"github.com/11ximi/Lite-App-Template/internal/framework"
	"github.com/11ximi/Lite-Kit/appkit"
	"github.com/egoist/mygo/ui"
)

type fakeBackend struct{}

func (fakeBackend) Enabled() bool                                       { return true }
func (fakeBackend) CurrentVersion() string                              { return "0.1.0" }
func (fakeBackend) RolledBack() string                                  { return "" }
func (fakeBackend) SetPrereleases(bool)                                 {}
func (fakeBackend) Check(context.Context) (appkit.PendingUpdate, error) { return nil, nil }
func (fakeBackend) Relaunch()                                           {}

// Sidebar navigation, feature interactions, command palette, and settings all wire cleanly.
func TestFrameworkShellNavigationAndPalette(t *testing.T) {
	rt, err := appkit.Bootstrap(appkit.BootstrapOptions[framework.CoreSettings]{
		AppID:   "lite-template-test",
		BaseDir: t.TempDir(),
		Defaults: func() framework.CoreSettings {
			return framework.CoreSettings{CloseToTray: true, Language: "en", Theme: "system", Accent: "terracotta", UpdatePolicy: framework.UpdatePolicyAutoNotify}
		},
	})
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	defer func() { _ = rt.Close() }()

	host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
	host.StartUpdater()
	defer host.StopUpdater()
	host.DrainPosts()

	tester := ui.NewTester(host.View, 1000, 1400)
	if host.Route() != "home" {
		t.Fatalf("initial route = %q, want home", host.Route())
	}

	// Jump to demo feature via sidebar.
	if err := tester.Click("Workspace"); err != nil {
		t.Fatalf("Click Workspace: %v", err)
	}
	if host.Route() != "demo" {
		t.Fatalf("route after clicking Workspace = %q, want demo", host.Route())
	}

	// Jump to Settings and verify feature + updater settings cards render.
	if err := tester.Click("Settings"); err != nil {
		t.Fatalf("Click Settings: %v", err)
	}
	tester.Advance(16 * time.Millisecond)
	if host.Route() != "settings" {
		t.Fatalf("route after clicking Settings = %q, want settings", host.Route())
	}
	if err := tester.Click("Check for Updates"); err != nil {
		t.Fatalf("Click Check for Updates: %v", err)
	}
	// Wait briefly for the fake check goroutine and drain its UI updates on the test thread.
	drained := 0
	deadline := time.Now().Add(time.Second)
	for drained < 2 && time.Now().Before(deadline) {
		if n := host.DrainPosts(); n > 0 {
			drained += n
			tester.Advance(16 * time.Millisecond)
			continue
		}
		time.Sleep(5 * time.Millisecond)
	}
	if drained < 2 {
		t.Fatalf("expected updater state + notice posts to drain, got %d", drained)
	}
}

type flowUpdate struct {
	version   string
	total     int64
	installed bool
}

func (u *flowUpdate) Version() string { return u.version }
func (u *flowUpdate) Install(_ context.Context, progress func(done, total int64)) error {
	progress(u.total/2, u.total)
	progress(u.total, u.total)
	u.installed = true
	return nil
}

type flowBackend struct {
	update     *flowUpdate
	checks     int
	relaunches int
}

func (b *flowBackend) Enabled() bool          { return true }
func (b *flowBackend) CurrentVersion() string { return "0.1.0" }
func (b *flowBackend) RolledBack() string     { return "" }
func (b *flowBackend) SetPrereleases(bool)    {}
func (b *flowBackend) Check(context.Context) (appkit.PendingUpdate, error) {
	b.checks++
	if b.update != nil {
		return b.update, nil
	}
	return nil, nil
}
func (b *flowBackend) Relaunch() { b.relaunches++ }

func testDefaults() framework.CoreSettings {
	return framework.CoreSettings{
		CloseToTray:  true,
		Language:     "en",
		Theme:        "system",
		Accent:       "terracotta",
		UpdatePolicy: framework.UpdatePolicyAutoNotify,
	}
}

func newTestRuntime(t *testing.T, id string, defaults framework.CoreSettings) *appkit.Runtime[framework.CoreSettings] {
	t.Helper()
	rt, err := appkit.Bootstrap(appkit.BootstrapOptions[framework.CoreSettings]{
		AppID:    id,
		BaseDir:  t.TempDir(),
		Defaults: func() framework.CoreSettings { return defaults },
	})
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close() })
	return rt
}

func waitForText(t *testing.T, host *framework.Host, tester *ui.Tester, what string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		host.DrainPosts()
		tester.Advance(16 * time.Millisecond)
		if tester.HasText(what) {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q; texts=%v", what, tester.Texts())
}

// Language switch rebuilds the UI and persists; theme mode and accent changes
// apply immediately and persist.
func TestLanguageThemeAccentSettings(t *testing.T) {
	rt := newTestRuntime(t, "lite-template-look-test", testDefaults())
	host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
	tester := ui.NewTester(host.View, 1000, 1400)
	tester.Advance(32 * time.Millisecond)
	if err := tester.Click("Settings"); err != nil {
		t.Fatalf("Click Settings: %v", err)
	}
	tester.Advance(32 * time.Millisecond)

	if err := tester.Click("中文"); err != nil {
		t.Fatalf("Click 中文: %v", err)
	}
	tester.Advance(64 * time.Millisecond)
	if host.Language() != "zh" {
		t.Fatalf("language = %q, want zh", host.Language())
	}
	for _, want := range []string{"设置", "通用", "外观", "强调色", "更新设置", "关于"} {
		if !tester.HasText(want) {
			t.Fatalf("Chinese UI missing %q: %v", want, tester.Texts())
		}
	}
	if got := rt.Config.Get().Language; got != "zh" {
		t.Fatalf("persisted language = %q", got)
	}
	if tester.HasText("Lite 生态") || tester.HasText("Lite-Kit") || tester.HasText("基于 MyGo") {
		t.Fatalf("unexpected About details: %v", tester.Texts())
	}

	before := tester.Image().RGBAAt(30, 30)
	if err := tester.Click("海蓝"); err != nil {
		t.Fatalf("Click 海蓝: %v", err)
	}
	tester.Advance(64 * time.Millisecond)
	if got := rt.Config.Get().Accent; got != "ocean" {
		t.Fatalf("persisted accent = %q, want ocean", got)
	}
	after := tester.Image().RGBAAt(30, 30)
	if before == after {
		t.Fatal("accent switch did not repaint the accent-colored brand mark")
	}

	if err := tester.Click("浅色"); err != nil {
		t.Fatalf("Click 浅色: %v", err)
	}
	tester.Advance(64 * time.Millisecond)
	if got := rt.Config.Get().Theme; got != "light" {
		t.Fatalf("persisted theme = %q, want light", got)
	}

	if err := tester.Click("English"); err != nil {
		t.Fatalf("Click English: %v", err)
	}
	tester.Advance(64 * time.Millisecond)
	if !tester.HasText("General") || !tester.HasText("Appearance") || !tester.HasText("Update settings") {
		t.Fatalf("English UI not restored: %v", tester.Texts())
	}
}

// Ctrl+K opens the Tern-proportioned palette; typing filters commands and Enter runs.
func TestCommandPaletteSearchAndRun(t *testing.T) {
	rt := newTestRuntime(t, "lite-template-palette-test", testDefaults())
	host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
	tester := ui.NewTester(host.View, 1100, 720)
	tester.Advance(32 * time.Millisecond)

	tester.Key(ui.Cmd, ui.KeyK)
	tester.Advance(100 * time.Millisecond)
	tester.Frame()
	for _, want := range []string{"All", "Pages", "Commands", "System", "Go to Home", "Enter"} {
		if !tester.HasText(want) {
			t.Fatalf("palette missing %q: %v", want, tester.Texts())
		}
	}
	tester.Type("settings")
	tester.Advance(64 * time.Millisecond)
	tester.Frame()
	if !tester.HasText("Open Settings") {
		t.Fatalf("filtered palette missing Open Settings: %v", tester.Texts())
	}
	tester.Key(0, ui.KeyEnter)
	tester.Advance(64 * time.Millisecond)
	if host.Route() != "settings" {
		t.Fatalf("route after palette Enter = %q, want settings", host.Route())
	}
}

// Check-only policy detects an update without downloading; the explicit
// button installs it. Policy selection persists.
func TestCheckOnlyUpdatePolicy(t *testing.T) {
	defaults := testDefaults()
	defaults.UpdatePolicy = framework.UpdatePolicyCheckOnly
	rt := newTestRuntime(t, "lite-template-update-test", defaults)
	update := &flowUpdate{version: "0.2.0", total: 100}
	backend := &flowBackend{update: update}
	host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), backend)
	host.StartUpdater()
	defer host.StopUpdater()
	host.DrainPosts()

	tester := ui.NewTester(host.View, 1000, 1400)
	tester.Advance(32 * time.Millisecond)
	if err := tester.Click("Settings"); err != nil {
		t.Fatalf("Click Settings: %v", err)
	}
	tester.Advance(32 * time.Millisecond)
	if err := tester.Click("Check for Updates"); err != nil {
		t.Fatalf("Click Check for Updates: %v", err)
	}
	waitForText(t, host, tester, "Download & Install")
	if host.UpdatesState().Phase != framework.UpdAvailable {
		t.Fatalf("phase = %v, want UpdAvailable", host.UpdatesState().Phase)
	}
	if update.installed {
		t.Fatal("check-only policy must not download automatically")
	}
	if err := tester.Click("Download & Install"); err != nil {
		t.Fatalf("Click Download & Install: %v", err)
	}
	waitForText(t, host, tester, "Restart to Update")
	if host.UpdatesState().Phase != framework.UpdReady {
		t.Fatalf("phase = %v, want UpdReady", host.UpdatesState().Phase)
	}
	if !update.installed {
		t.Fatal("Download & Install did not install the update")
	}

	if err := tester.Click("Manual only"); err != nil {
		t.Fatalf("Click Manual only: %v", err)
	}
	tester.Advance(64 * time.Millisecond)
	if got := rt.Config.Get().UpdatePolicy; got != framework.UpdatePolicyManual {
		t.Fatalf("persisted policy = %q, want manual", got)
	}
}

func TestBackgroundUpdatePolicies(t *testing.T) {
	for _, policy := range []string{framework.UpdatePolicyAutoNotify, framework.UpdatePolicyAutoRestart, framework.UpdatePolicyManual} {
		t.Run(policy, func(t *testing.T) {
			cfg := testDefaults()
			cfg.UpdatePolicy = policy
			rt := newTestRuntime(t, "lite-template-policy", cfg)
			backend := &flowBackend{update: &flowUpdate{version: "0.2.0", total: 100}}
			host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), backend)
			tester := ui.NewTester(host.View, 1100, 720)
			defer tester.Close()

			// Advance the real scheduler through startup and two periodic ticks
			// without waiting on wall time or replacing its timers.
			synctest.Test(t, func(t *testing.T) {
				host.StartUpdater()
				defer host.StopUpdater()
				time.Sleep(13 * time.Hour)
				synctest.Wait()
				if policy == framework.UpdatePolicyManual {
					if backend.checks != 0 || host.UpdatesState().Phase != framework.UpdIdle {
						t.Fatalf("manual policy ran %d checks, state %+v", backend.checks, host.UpdatesState())
					}
					return
				}
				if backend.checks != 1 || !backend.update.installed || host.UpdatesState().Phase != framework.UpdReady {
					t.Fatalf("checks=%d installed=%v state=%+v", backend.checks, backend.update.installed, host.UpdatesState())
				}
			})
			for host.DrainPosts() > 0 {
			}
			tester.Advance(200 * time.Millisecond)
			wantRestart := 0
			if policy == framework.UpdatePolicyAutoRestart {
				wantRestart = 1
			}
			if backend.relaunches != wantRestart {
				t.Fatalf("relaunches=%d, want %d", backend.relaunches, wantRestart)
			}
			notice := host.T("updates.noticeInstalled", app.Metadata.AppName, backend.update.version)
			if tester.HasText(notice) != (policy == framework.UpdatePolicyAutoNotify) {
				t.Fatalf("unexpected restart reminder state: %v", tester.Texts())
			}
		})
	}
}

func TestCustomAccent(t *testing.T) {
	rt := newTestRuntime(t, "lite-template-color", testDefaults())
	host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
	host.Navigate("settings")
	tester := ui.NewTester(host.View, 1000, 1400)
	defer tester.Close()
	tester.Advance(32 * time.Millisecond)
	before := tester.Image().RGBAAt(30, 30)
	if !tester.Checked("Terracotta") || tester.HasExactText("Apply") {
		t.Fatal("expected the default swatch and a closed custom color editor")
	}
	if err := tester.Click("Custom color"); err != nil {
		t.Fatal(err)
	}
	tester.Type("#2fa")
	tester.Key(0, ui.KeyEnter)
	tester.Advance(32 * time.Millisecond)
	if got := rt.Config.Get().Accent; got != "terracotta" {
		t.Fatalf("incomplete color persisted: %q", got)
	}
	tester.Type("abc")
	if err := tester.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(64 * time.Millisecond)
	if got := rt.Config.Get().Accent; got != "#2FAABC" || tester.Image().RGBAAt(30, 30) == before {
		t.Fatalf("custom color not applied: %q", got)
	}
	if !tester.Checked("Custom color") || tester.Checked("Terracotta") || tester.HasExactText("Apply") {
		t.Fatal("custom swatch should be selected with the editor closed")
	}
	if got := framework.AccentPresetByID("#gggggg").ID; got != "terracotta" {
		t.Fatalf("invalid color selected: %q", got)
	}
}

func TestMinimumWindowSearchAndNavigation(t *testing.T) {
	for _, lang := range []string{"en", "zh"} {
		t.Run(lang, func(t *testing.T) {
			cfg := testDefaults()
			cfg.Language = lang
			rt := newTestRuntime(t, "lite-template-min", cfg)
			host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
			tester := ui.NewTester(host.View, 1100, 720)
			defer tester.Close()
			tester.Resize(720, 500)
			visible := func(key string) {
				t.Helper()
				tester.Advance(200 * time.Millisecond)
				r, ok := tester.Find(host.T(key))
				if !ok || r.Empty() || r.X < 0 || r.Y < 0 || r.X+r.W > 720 || r.Y+r.H > 500 {
					t.Fatalf("%s outside window: %+v", key, r)
				}
			}
			visible("home.openPalette")
			if err := tester.Click(host.T("home.placeholder")); err != nil {
				t.Fatal(err)
			}
			tester.Type("settings")
			tester.Key(0, ui.KeyEnter)
			visible("palette.openSettings")
			if tester.HasText(host.T("palette.goTo", host.T("nav.home"))) {
				t.Fatal("home search lost its query")
			}
			tester.Key(0, ui.KeyEnter)
			visible("settings.general")
			tester.Key(ui.Cmd, ui.KeyK)
			visible("palette.hintClose")
			visible("palette.tabAll")
			tester.Key(0, ui.KeyEscape)
			visible("settings.language")
		})
	}
}

func TestSidebarSurfaceWhenInactive(t *testing.T) {
	rt := newTestRuntime(t, "lite-template-sidebar", testDefaults())
	host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
	tester := ui.NewTester(host.View, 720, 500)
	defer tester.Close()
	for _, dark := range []bool{false, true} {
		tester.SetDark(dark)
		tester.SetWindowActive(true)
		tester.Advance(200 * time.Millisecond)
		active := tester.Image().RGBAAt(20, 300)
		tester.SetWindowActive(false)
		tester.Advance(200 * time.Millisecond)
		if got := tester.Image().RGBAAt(20, 300); got != active {
			t.Errorf("dark=%t: inactive sidebar changed from %v to %v", dark, active, got)
		}
	}
}

func TestCompactSettingsLayout(t *testing.T) {
	for _, lang := range []string{"zh", "en"} {
		t.Run(lang, func(t *testing.T) {
			cfg := testDefaults()
			cfg.Language = lang
			rt := newTestRuntime(t, "lite-template-compact", cfg)
			host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
			host.StartUpdater()
			defer host.StopUpdater()
			host.DrainPosts()
			tester := ui.NewTester(host.View, 720, 500)
			defer tester.Close()
			tester.Advance(64 * time.Millisecond)
			if tester.HasText("0.1.0") || tester.HasExactText("就绪") || tester.HasExactText("Ready") {
				t.Fatalf("status footer still visible: %v", tester.Texts())
			}
			if err := tester.Click(host.T("nav.settings")); err != nil {
				t.Fatal(err)
			}
			tester.Advance(64 * time.Millisecond)
			tester.Scroll(ui.Point{X: 500, Y: 300}, 0, 240)
			tester.Advance(200 * time.Millisecond)
			custom, ok := tester.Find(host.T("settings.customAccent"))
			if !ok || custom.X+custom.W > 720 || custom.Y+custom.H > 500 {
				t.Fatalf("custom swatch not visible: %+v", custom)
			}
			for _, p := range framework.AccentPresets {
				r, ok := tester.Find(host.T("accent." + p.ID))
				if !ok || r.Y != custom.Y || r.W != custom.W || r.X+r.W > custom.X {
					t.Fatalf("misaligned swatch %s: %+v, custom: %+v", p.ID, r, custom)
				}
			}
			tester.Scroll(ui.Point{X: 500, Y: 300}, 0, 1700)
			tester.Advance(200 * time.Millisecond)
			title, ok := tester.Find(host.T("about.title"))
			if !ok {
				t.Fatal("missing About")
			}
			for _, text := range []string{"0.1.0", "GitHub"} {
				r, ok := tester.Find(text)
				if !ok || r.Y >= title.Y+title.H || r.Y+r.H <= title.Y || r.X+r.W > 720 {
					t.Fatalf("%s is outside About row: %+v", text, r)
				}
			}
		})
	}
}

func TestIntegratedTitleBar(t *testing.T) {
	rt := newTestRuntime(t, "lite-template-titlebar", testDefaults())
	host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
	tester := ui.NewTester(host.View, 720, 500)
	defer tester.Close()
	tester.SetTitleBar(ui.TitleBar{Height: 32, Bottom: 32, Right: 138})
	tester.Advance(64 * time.Millisecond)
	for _, x := range []float32{90, 400} {
		point := ui.Point{X: x, Y: 16}
		if !tester.DragRegionAt(point) {
			t.Errorf("missing drag region at %v", point)
		}
		tester.ClickCount(point, 2)
	}
	if tester.TitleBarDoubleClicks() != 2 || tester.DragRegionAt(ui.Point{X: 670, Y: 16}) {
		t.Error("title bar must handle double clicks and leave window buttons clear")
	}
	if err := tester.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(64 * time.Millisecond)
	if !tester.HasText("General") {
		t.Fatal("settings navigation failed")
	}
	tester.Scroll(ui.Point{X: 500, Y: 300}, 0, 1700)
	tester.Advance(200 * time.Millisecond)
	if r, ok := tester.Find("GitHub"); !ok || r.Y+r.H > 500 {
		t.Fatalf("About clipped: %+v", r)
	}
	tester.SetTitleBar(ui.TitleBar{})
	tester.Advance(64 * time.Millisecond)
	if tester.DragRegionAt(ui.Point{X: 400, Y: 16}) {
		t.Fatal("drag region remained in full screen")
	}
}
