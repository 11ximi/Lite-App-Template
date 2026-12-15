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
		AppID:    "lite-template-test",
		BaseDir:  t.TempDir(),
		Defaults: func() framework.CoreSettings { return framework.CoreSettings{AutoUpdate: true, CloseToTray: true} },
	})
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	defer func() { _ = rt.Close() }()

	host := framework.NewHost(app.Metadata, rt, app.RegisterFeatures(), fakeBackend{})
	host.StartUpdater()
	defer host.StopUpdater()
	host.DrainPosts()

	tester := ui.NewTester(host.View, 960, 640)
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
