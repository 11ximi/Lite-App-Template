// Package framework provides this template's modular, feature-oriented desktop
// shell and its Claude Desktop-inspired visual design. It uses official
// github.com/egoist/mygo UI and Lite-Kit's UI-free appkit runtime.
//
// Business capabilities live in isolated packages under internal/features/ and
// plug into Host via the Feature interface. Existing applications upgrading
// MyGo do not need to copy this template's shell or design; see AGENTS.md.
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
	Title(h *Host) string
	Icon() *ui.SVG
	View(h *Host)
}

// SectionedFeature is an optional interface for grouping sidebar items under a
// custom section heading (defaults to "Pages").
type SectionedFeature interface {
	Section(h *Host) string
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
	CloseToTray  bool   `json:"close_to_tray"`
	Language     string `json:"language"`      // "en" or "zh"
	Theme        string `json:"theme"`         // "system", "light" or "dark"
	Accent       string `json:"accent"`        // AccentPresets ID or #RRGGBB
	UpdatePolicy string `json:"update_policy"` // see UpdatePolicy* constants
}

func defaultCoreSettings() CoreSettings {
	return CoreSettings{
		CloseToTray:  true,
		Language:     "en",
		Theme:        "system",
		Accent:       "terracotta",
		UpdatePolicy: UpdatePolicyAutoNotify,
	}
}

// Meta returns the application metadata.
func (h *Host) Meta() Metadata { return h.meta }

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
	h.OpenCommandPaletteWithQuery("")
}

// OpenCommandPaletteWithQuery starts the command search with the given text.
func (h *Host) OpenCommandPaletteWithQuery(query string) {
	h.palette.query.Set(query)
	h.palette.open.Set(true)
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

// SetStatus shows feature feedback without a persistent sidebar footer.
func (h *Host) SetStatus(msg string) {
	if msg != "" {
		h.Toast(msg)
	}
}

// Language returns the active UI language code ("en" or "zh").
func (h *Host) Language() string { return h.lang.Get() }

// SetLanguage persists and applies the interface language immediately.
func (h *Host) SetLanguage(lang string) {
	if lang != "zh" {
		lang = "en"
	}
	h.lang.Set(lang)
	idx := 0
	if lang == "zh" {
		idx = 1
	}
	if h.langIdx.Peek() != idx {
		h.langIdx.Set(idx)
	}
	h.refreshTrayMenu()
}

// SetUpdatePolicy persists the automatic update policy.
func (h *Host) SetUpdatePolicy(policy string) {
	switch policy {
	case UpdatePolicyAutoRestart, UpdatePolicyAutoNotify, UpdatePolicyCheckOnly, UpdatePolicyManual:
		h.policy.Set(policy)
	default:
		h.policy.Set(UpdatePolicyAutoNotify)
	}
}

// Post dispatches fn onto the UI thread when a window is attached, or executes
// it inline in headless ui.NewTester tests.
func (h *Host) Post(fn func()) {
	h.post(fn)
}
