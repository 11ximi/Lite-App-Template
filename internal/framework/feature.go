// Package framework provides a modular, feature-oriented desktop application
// shell built on github.com/11ximi/Lite-Kit and official github.com/egoist/mygo.
//
// Business capabilities live in isolated packages under internal/features/ and
// plug into Host via the Feature interface. Keep framework code generic so new
// apps can focus exclusively on features.
package framework

import (
	"log/slog"

	"github.com/11ximi/Lite-Kit/appkit"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// CommandAction pairs a Command Palette item with the handler executed when
// the user picks it.
type CommandAction struct {
	Item command.Item
	Run  func()
}

// Feature is a self-contained vertical slice registered into the desktop shell.
// Implement this interface in internal/features/<name>/ to add a page.
type Feature interface {
	ID() string
	Title() string
	Icon() *ui.SVG
	View(h *Host)
}

// SectionedFeature is an optional interface for grouping sidebar items under a
// custom section heading (defaults to the application name).
type SectionedFeature interface {
	Section() string
}

// BadgeFeature is an optional interface for displaying a live badge in the
// sidebar item (hidden when the returned string is empty).
type BadgeFeature interface {
	Badge() string
}

// CommandProvider is an optional interface allowing a Feature to expose
// searchable actions in the global Ctrl+K / Cmd+K Command Palette.
type CommandProvider interface {
	Commands(h *Host) []CommandAction
}

// SettingsProvider is an optional interface allowing a Feature to render its
// own settings card inside the unified Settings view.
type SettingsProvider interface {
	SettingsView(h *Host)
}

// Metadata describes application identity and packaging/repository links.
type Metadata struct {
	AppName    string
	Slug       string
	Summary    string
	RepoURL    string
	Width      int
	Height     int
	MinWidth   int
	MinHeight  int
	EnableTray bool
}

// CoreSettings holds framework-level persisted preferences.
type CoreSettings struct {
	AutoUpdate  bool `json:"auto_update"`
	CloseToTray bool `json:"close_to_tray"`
}

func defaultCoreSettings() CoreSettings {
	return CoreSettings{
		AutoUpdate:  true,
		CloseToTray: true,
	}
}

// Paths returns the application's standard OS directories.
func (h *Host) Paths() appkit.Paths { return h.rt.Paths }

// Logger returns the application's structured rotating file logger.
func (h *Host) Logger() *slog.Logger { return h.rt.Logger.Logger }

// Navigate switches the active route (a registered Feature ID or "settings").
func (h *Host) Navigate(routeID string) {
	h.route.Set(routeID)
}

// OpenCommandPalette opens the global searchable Ctrl+K command palette.
func (h *Host) OpenCommandPalette() {
	h.palette.Open.Set(true)
}

// Toast shows a short non-intrusive notification in the active window.
func (h *Host) Toast(msg string) {
	h.post(func() {
		if c := h.uiCtx; c != nil {
			c.Toast(msg)
		} else if c := ui.Current(); c != nil {
			c.Toast(msg)
		}
	})
}

// SetStatus updates the left-side message shown in the bottom status bar.
func (h *Host) SetStatus(msg string) {
	h.post(func() {
		h.statusText.Set(msg)
	})
}

// Post dispatches fn onto the UI thread when a window is attached, or executes
// it inline in headless ui.NewTester tests.
func (h *Host) Post(fn func()) {
	h.post(fn)
}
