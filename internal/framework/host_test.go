package framework_test

import (
	"context"
	"testing"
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
	relaunches int
}

func (b *flowBackend) Enabled() bool          { return true }
func (b *flowBackend) CurrentVersion() string { return "0.1.0" }
func (b *flowBackend) RolledBack() string     { return "" }
func (b *flowBackend) SetPrereleases(bool)    {}
func (b *flowBackend) Check(context.Context) (appkit.PendingUpdate, error) {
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
	if tester.HasText("Pure-Go native desktop app") {
		t.Fatalf("English About summary leaked into Chinese UI: %v", tester.Texts())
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
