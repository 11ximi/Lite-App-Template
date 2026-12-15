package framework

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/11ximi/Lite-Kit/appkit"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

const routeSettings = "settings"

type navItem struct {
	ID    string
	Label string
	Icon  *ui.SVG
	Badge func() string
}

type navSection struct {
	Title string
	Items []navItem
}

type updatePolicyOption struct {
	ID       string
	TitleKey string
	DescKey  string
}

var updatePolicyOptions = []updatePolicyOption{
	{UpdatePolicyAutoRestart, "updates.policyAutoRestart", "updates.policyAutoRestartDesc"},
	{UpdatePolicyAutoNotify, "updates.policyAutoNotify", "updates.policyAutoNotifyDesc"},
	{UpdatePolicyCheckOnly, "updates.policyCheckOnly", "updates.policyCheckOnlyDesc"},
	{UpdatePolicyManual, "updates.policyManual", "updates.policyManualDesc"},
}

func normalizeCoreSettings(c CoreSettings) CoreSettings {
	if c.Language != "zh" {
		c.Language = "en"
	}
	switch c.Theme {
	case "light", "dark":
	default:
		c.Theme = "system"
	}
	foundAccent := false
	for _, p := range AccentPresets {
		if p.ID == c.Accent {
			foundAccent = true
			break
		}
	}
	if !foundAccent {
		c.Accent = "terracotta"
	}
	switch c.UpdatePolicy {
	case UpdatePolicyAutoRestart, UpdatePolicyAutoNotify, UpdatePolicyCheckOnly, UpdatePolicyManual:
	default:
		c.UpdatePolicy = UpdatePolicyAutoNotify
	}
	return c
}

func langToIdx(lang string) int {
	if lang == "zh" {
		return 1
	}
	return 0
}

func themeToIdx(mode string) int {
	switch mode {
	case "light":
		return 1
	case "dark":
		return 2
	default:
		return 0
	}
}

func idxToTheme(idx int) string {
	switch idx {
	case 1:
		return "light"
	case 2:
		return "dark"
	default:
		return "system"
	}
}

// Host orchestrates the desktop window, feature modules, command palette,
// system tray, persistent settings, and signed auto-updater.
type Host struct {
	meta     Metadata
	rt       *appkit.Runtime[CoreSettings]
	updates  *updateController
	features []Feature
	byID     map[string]Feature

	win        *mygo.Window
	uiCtx      *ui.Context
	tray       *mygo.Tray
	quitting   bool
	postMu     sync.Mutex
	pending    []func()
	route      *ui.Signal[string]
	palette    *paletteState
	closeTray  *ui.Signal[bool]
	lang       *ui.Signal[string]
	langIdx    *ui.Signal[int]
	themeMode  *ui.Signal[string]
	themeIdx   *ui.Signal[int]
	accent     *ui.Signal[string]
	policy     *ui.Signal[string]
	updState   *ui.Signal[UpdateState]
	statusText *ui.Signal[string]
}

// NewHost builds a Host from an initialized appkit.Runtime and a slice of
// Feature modules. Pass a custom UpdateBackend in tests; pass nil in production.
func NewHost(meta Metadata, rt *appkit.Runtime[CoreSettings], features []Feature, backend appkit.UpdateBackend) *Host {
	if meta.AppName == "" {
		meta.AppName = "Lite App"
	}
	if meta.Width <= 0 {
		meta.Width = 1100
	}
	if meta.Height <= 0 {
		meta.Height = 720
	}
	if meta.MinWidth <= 0 {
		meta.MinWidth = 720
	}
	if meta.MinHeight <= 0 {
		meta.MinHeight = 500
	}

	byID := make(map[string]Feature, len(features))
	initialRoute := routeSettings
	for i, f := range features {
		byID[f.ID()] = f
		if i == 0 {
			initialRoute = f.ID()
		}
	}

	cfg := normalizeCoreSettings(rt.Config.Get())
	h := &Host{
		meta:       meta,
		rt:         rt,
		features:   features,
		byID:       byID,
		route:      ui.NewSignal(initialRoute),
		palette:    newPaletteState(),
		closeTray:  ui.NewSignal(cfg.CloseToTray),
		lang:       ui.NewSignal(cfg.Language),
		langIdx:    ui.NewSignal(langToIdx(cfg.Language)),
		themeMode:  ui.NewSignal(cfg.Theme),
		themeIdx:   ui.NewSignal(themeToIdx(cfg.Theme)),
		accent:     ui.NewSignal(cfg.Accent),
		policy:     ui.NewSignal(cfg.UpdatePolicy),
		updState:   ui.NewSignal(UpdateState{Phase: UpdIdle}),
		statusText: ui.NewSignal(""),
	}

	h.updates = newUpdateController(struct {
		appName        string
		backend        appkit.UpdateBackend
		logger         *slog.Logger
		policy         func() string
		tr             func(key string, args ...any) string
		onChange       func(UpdateState)
		onNotice       func(msg string, isErr bool)
		beforeRelaunch func()
	}{
		appName: meta.AppName,
		backend: backend,
		logger:  rt.Logger.Logger,
		policy:  func() string { return h.policy.Peek() },
		tr:      func(key string, args ...any) string { return h.T(key, args...) },
		onChange: func(st UpdateState) {
			h.post(func() {
				h.updState.Set(st)
				h.refreshTrayMenu()
				if st.Phase == UpdReady {
					switch h.policy.Peek() {
					case UpdatePolicyAutoRestart:
						h.updates.Relaunch()
					case UpdatePolicyAutoNotify:
						h.Toast(h.T("updates.noticeInstalled", h.meta.AppName, st.NextVersion))
					}
				}
			})
		},
		onNotice: func(msg string, _ bool) {
			h.Toast(msg)
		},
		beforeRelaunch: func() {
			h.quitting = true
			h.saveConfig()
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
		h.updates.Start()
	})
	defer h.updates.Stop()
	return mygo.App.Run()
}

// StartUpdater starts background update checks (exposed for headless tests).
func (h *Host) StartUpdater() { h.updates.Start() }

// StopUpdater stops background update checks cleanly.
func (h *Host) StopUpdater() { h.updates.Stop() }

// Route returns the active route ID.
func (h *Host) Route() string { return h.route.Get() }

// UpdatesState returns the current updater state snapshot.
func (h *Host) UpdatesState() UpdateState { return h.updates.State() }

func (h *Host) snapshotConfig() CoreSettings {
	return normalizeCoreSettings(CoreSettings{
		CloseToTray:  h.closeTray.Peek(),
		Language:     h.lang.Peek(),
		Theme:        h.themeMode.Peek(),
		Accent:       h.accent.Peek(),
		UpdatePolicy: h.policy.Peek(),
	})
}

func (h *Host) saveConfig() {
	_ = h.rt.Config.Save(h.snapshotConfig())
}

func (h *Host) applyTheme() {
	c := ui.Current()
	if c == nil {
		c = h.uiCtx
	}
	if c == nil {
		return
	}
	light := templateLightTheme(h.accent.Peek())
	dark := templateDarkTheme(h.accent.Peek())
	switch h.themeMode.Peek() {
	case "light":
		c.SetTheme(light)
	case "dark":
		c.SetTheme(dark)
	default:
		c.SetThemes(light, dark)
	}
}

// View builds the reactive Native UI tree once.
func (h *Host) View() {
	h.uiCtx = ui.Current()

	// Persist and apply framework settings automatically when toggled.
	ui.Watch(h.closeTray.Get, func(_, _ bool) { h.saveConfig() })
	ui.Watch(h.langIdx.Get, func(idx, prev int) {
		if idx == prev {
			return
		}
		lang := "en"
		if idx == 1 {
			lang = "zh"
		}
		if h.lang.Peek() != lang {
			h.lang.Set(lang)
		}
		h.statusText.Set("")
		h.saveConfig()
		h.refreshTrayMenu()
	})
	ui.Watch(h.themeIdx.Get, func(idx, prev int) {
		if idx == prev {
			return
		}
		mode := idxToTheme(idx)
		if h.themeMode.Peek() != mode {
			h.themeMode.Set(mode)
		}
		h.saveConfig()
	})
	ui.Watch(h.accent.Get, func(_, _ string) { h.saveConfig() })
	ui.Watch(h.policy.Get, func(_, _ string) { h.saveConfig() })
	ui.Watch(h.palette.open.Get, func(open, _ bool) {
		if !open {
			h.palette.query.Set("")
			h.palette.category.Set("")
		}
	})

	// Global keyboard shortcuts: Cmd/Ctrl+K toggles the Command Palette,
	// Cmd/Ctrl+, opens Settings.
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		h.palette.open.Set(!h.palette.open.Get())
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		h.Navigate(routeSettings)
	})

	// Rebuild the tree when language, theme mode or accent color changes so
	// every localized label and accent-dependent style updates immediately.
	ui.DynamicOn(func() string {
		return h.lang.Get() + "\x00" + h.themeMode.Get() + "\x00" + h.accent.Get()
	}, func(string) {
		h.applyTheme()
		h.buildTree()
	})
}

func (h *Host) buildTree() {
	ui.ToastViewport(func(v ui.Element) {
		v.Style(s.AlignSelf(s.Center), s.Margin(SpaceLG, 0, 0, 0))
	})

	ui.Column().Style(StylePage).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			h.sidebarView()
			ui.Column().Style(
				s.Grow(1), s.Height(s.Fill), s.MinHeight(0),
				s.Background(s.Palette.Background),
			).Children(func() {
				ui.DynamicOn(h.route.Get, func(route string) {
					if route == routeSettings {
						h.settingsView()
						return
					}
					if feat, ok := h.byID[route]; ok {
						feat.View(h)
						return
					}
					ui.Column().Style(StyleContentColumn).Children(func() {
						ui.Text(h.T("nav.notFound", route)).Style(StyleMuted)
					})
				})
			})
		})
	})

	h.buildPalette(h.collectCommands())
}

func (h *Host) sidebarView() {
	sections := h.buildNavSections()

	ui.Column().Style(
		s.Width(SidebarWidth),
		s.Height(s.Fill),
		s.Background(s.Palette.Selection),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		// Brand row.
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(16, 14, 12, 16),
			s.Gap(10),
			s.Align(s.Center),
		).Children(func() {
			ui.Box().Style(
				s.Size(28, 28),
				s.Radius(RadiusSM),
				s.Background(s.Palette.Accent),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				Icon(Icons.Sparkles(), 16).Style(s.TextColor(s.Palette.AccentText))
			})
			ui.Text(h.meta.AppName).Style(
				s.FontSize(15),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true),
			)
		})

		// Primary action, styled like Claude's "New chat" button.
		ui.Column().Style(s.Padding(0, 8, 8, 8)).Children(func() {
			ui.ButtonBase().Label(h.T("nav.commandsLabel")).OnClick(func() {
				h.OpenCommandPalette()
			}).Style(
				s.Width(s.Fill),
				s.Padding(8, 12),
				s.Radius(RadiusMD),
				s.Gap(10),
				s.Align(s.Center),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.TextColor(s.Palette.Text),
			).Children(func() {
				Icon(Icons.Search(), 15).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(h.T("nav.commands")).Style(s.FontSize(13), s.FontWeight(s.Medium))
				ui.Spacer()
				ui.Text("Ctrl K").Style(StyleCaption)
			})
		})

		// Navigation sections.
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(2)).Children(func() {
				for _, sec := range sections {
					if sec.Title != "" {
						ui.Text(strings.ToUpper(sec.Title)).Style(StyleCaption, s.Padding(8, 10, 4, 10))
					}
					for _, it := range sec.Items {
						h.navItemView(it)
					}
				}
			})
		})

		// Settings + status footer.
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(8),
			s.Gap(2),
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(s.Palette.Border),
		).Children(func() {
			h.navItemView(navItem{
				ID:    routeSettings,
				Label: h.T("nav.settings"),
				Icon:  Icons.Settings(),
			})
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(4, 10),
				s.Gap(6),
				s.Align(s.Center),
			).Children(func() {
				ui.Text(func() string {
					if v := h.statusText.Get(); v != "" {
						return v
					}
					return h.T("nav.ready")
				}).Style(StyleCaption, s.SingleLine(true), s.Grow(1))
				ui.Show(func() bool {
					return h.updState.Get().Phase == UpdReady
				}, func() {
					ui.Link(func() string {
						return h.T("status.updateReady", h.updState.Get().NextVersion)
					}, "").OnClick(func() {
						h.updates.Relaunch()
					})
				}, func() {
					ui.Text(func() string {
						if v := h.updState.Get().CurrentVersion; v != "" {
							return "v" + strings.TrimPrefix(v, "v")
						}
						return ""
					}).Style(StyleCaption)
				})
			})
		})
	})
}

func (h *Host) navItemView(it navItem) ui.Element {
	selected := func() bool { return h.route.Get() == it.ID }
	return ui.ButtonBase().Label(it.Label).OnClick(func() {
		h.Navigate(it.ID)
	}).Style(
		s.Width(s.Fill),
		s.Padding(8, 10),
		s.Gap(10),
		s.Radius(RadiusMD),
		s.Align(s.Center),
		s.Background(func() s.Color {
			if selected() {
				return s.Palette.Surface
			}
			return s.Transparent
		}),
		s.TextColor(func() s.Color {
			if selected() {
				return s.Palette.Text
			}
			return s.Palette.TextMuted
		}),
		s.Hover(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text)),
	).Children(func() {
		if it.Icon != nil {
			Icon(it.Icon, 16)
		}
		ui.Text(it.Label).Style(s.FontSize(13), s.FontWeight(s.Medium), s.Grow(1), s.SingleLine(true))
		if it.Badge != nil {
			ui.Show(func() bool { return it.Badge() != "" }, func() {
				ui.Badge(it.Badge)
			})
		}
	})
}

func (h *Host) buildNavSections() []navSection {
	order := []string{}
	grouped := map[string][]navItem{}
	defaultSec := h.T("nav.pages")

	for _, f := range h.features {
		if f.ID() == routeSettings {
			continue
		}
		sec := defaultSec
		if sf, ok := f.(SectionedFeature); ok {
			if custom := strings.TrimSpace(sf.Section(h)); custom != "" {
				sec = custom
			}
		}
		if _, exists := grouped[sec]; !exists {
			order = append(order, sec)
		}
		item := navItem{
			ID:    f.ID(),
			Label: f.Title(h),
			Icon:  f.Icon(),
		}
		if bf, ok := f.(BadgeFeature); ok {
			item.Badge = bf.Badge
		}
		grouped[sec] = append(grouped[sec], item)
	}

	sections := make([]navSection, 0, len(order))
	for _, title := range order {
		sections = append(sections, navSection{
			Title: title,
			Items: grouped[title],
		})
	}
	return sections
}

func (h *Host) settingsView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(StyleContentColumn).Children(func() {
			ui.Column().Style(s.Gap(SpaceXS)).Children(func() {
				ui.Text(h.T("settings.title")).Style(StylePageTitle)
				ui.Text(h.T("settings.subtitle")).Style(StyleMuted)
			})

			// General
			SettingsSection(h.T("settings.general"), h.T("settings.generalDesc"), func() {
				SettingRow(h.T("settings.language"), h.T("settings.languageDesc"), func() {
					ui.Segmented(h.langIdx, "English", "中文").
						Label(h.T("settings.language")).
						Style(s.Height(32))
				})
				if h.meta.EnableTray {
					SettingSwitch(h.T("settings.closeButton"), h.T("settings.closeTrayDesc"), h.closeTray)
				}
			})

			// Appearance
			SettingsSection(h.T("settings.appearance"), h.T("settings.appearanceDesc"), func() {
				SettingRow(h.T("settings.theme"), h.T("settings.themeDesc"), func() {
					ui.Segmented(h.themeIdx,
						h.T("settings.themeSystem"),
						h.T("settings.themeLight"),
						h.T("settings.themeDark"),
					).Label(h.T("settings.theme")).Style(s.Height(ControlHeight))
				})
				ui.Divider()
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Column().Style(s.Gap(2)).Children(func() {
						ui.Text(h.T("settings.accent")).Style(
							s.FontSize(13),
							s.FontWeight(s.Medium),
							s.TextColor(s.Palette.Text),
						)
						ui.Text(h.T("settings.accentDesc")).Style(
							s.FontSize(12),
							s.TextColor(s.Palette.TextMuted),
						)
					})
					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
						for _, p := range AccentPresets {
							preset := p
							label := h.T("accent." + preset.ID)
							selected := func() bool { return h.accent.Get() == preset.ID }
							ui.ButtonBase().Label(label).OnClick(func() {
								h.accent.Set(preset.ID)
							}).Style(
								s.Padding(7, 10),
								s.Radius(RadiusMD),
								s.Gap(8),
								s.Align(s.Center),
								s.BorderWidth(1),
								s.BorderColor(func() s.Color {
									if selected() {
										return s.Palette.Text
									}
									return s.Palette.Border
								}),
								s.Background(func() s.Color {
									if selected() {
										return s.Palette.SurfaceHover
									}
									return s.Transparent
								}),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
							).Children(func() {
								ui.Box().Style(s.Size(14, 14), s.Radius(7), s.Background(s.Hex(preset.Hex)))
								ui.Text(label).Style(
									s.FontSize(12),
									s.FontWeight(s.Medium),
									s.TextColor(s.Palette.Text),
								)
								ui.Show(selected, func() {
									Icon(Icons.Check(), 12).Style(s.TextColor(s.Palette.Text))
								})
							})
						}
					})
				})
			})

			// Updates
			h.updatesSection()

			// Feature-owned settings cards
			for _, f := range h.features {
				if sp, ok := f.(SettingsProvider); ok {
					sp.SettingsView(h)
				}
			}

			// About
			h.aboutSection()

			ui.Box().Style(s.Height(SpaceXL))
		})
	})
}

func (h *Host) updatesSection() {
	Card(h.T("settings.updates"), h.T("settings.updatesDesc"), func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(SpaceSM)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(h.T("updates.policy")).Style(
					s.FontSize(13),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
				)
				ui.Text(h.T("updates.policyDesc")).Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				)
			})
			ui.RadioGroup(func() {
				for _, opt := range updatePolicyOptions {
					o := opt
					ui.Column().Style(
						s.Width(s.Fill),
						s.Padding(6, 8),
						s.Gap(1),
						s.Radius(RadiusSM),
						s.When(func() bool { return h.policy.Get() == o.ID }, s.Background(s.Palette.SurfaceHover)),
					).Children(func() {
						ui.Radio(h.policy, o.ID, h.T(o.TitleKey))
						ui.Text(h.T(o.DescKey)).Style(
							s.FontSize(12),
							s.TextColor(s.Palette.TextMuted),
							s.PaddingLeft(24),
						)
					})
				}
			})
		})

		ui.Divider()

		ui.Row().Style(s.Width(s.Fill), s.Gap(SpaceLG), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(8), s.MinWidth(0)).Children(func() {
				ui.Text(func() string {
					text, _ := h.updateStatusText(h.updState.Get())
					return text
				}).Style(
					s.FontSize(12),
					s.TextColor(func() s.Color {
						_, isErr := h.updateStatusText(h.updState.Get())
						if isErr {
							return s.Palette.Danger
						}
						return s.Palette.TextMuted
					}),
				)
				ui.Box().Style(s.Width(s.Fill), s.Height(6)).Children(func() {
					ui.Show(func() bool {
						p := h.updState.Get().Phase
						return p == UpdDownloading || p == UpdReady
					}, func() {
						ui.ProgressBar(func() float64 {
							return h.updState.Get().Progress
						}).Style(s.Width(s.Fill))
					})
				})
			})
			ui.Show(func() bool {
				return h.updState.Get().Phase == UpdReady
			}, func() {
				ui.PrimaryButton(h.T("updates.restart")).Style(StylePrimaryButton).OnClick(func() {
					h.updates.Relaunch()
				})
			}, func() {
				ui.Show(func() bool {
					return h.updState.Get().Phase == UpdAvailable
				}, func() {
					ui.PrimaryButton(h.T("updates.downloadInstall")).Style(StylePrimaryButton).OnClick(func() {
						h.updates.DownloadNow()
					})
				}, func() {
					ui.Button(func() string {
						switch h.updState.Get().Phase {
						case UpdChecking:
							return h.T("updates.checkingButton")
						case UpdDownloading:
							return h.T("updates.downloadingButton")
						case UpdError:
							return h.T("updates.retry")
						default:
							return h.T("updates.check")
						}
					}).Disabled(func() bool {
						st := h.updState.Get()
						return !st.Supported || st.Phase == UpdChecking || st.Phase == UpdDownloading
					}).Style(StyleButton).OnClick(func() {
						h.updates.CheckNow(true)
					})
				})
			})
		})
	})
}

func (h *Host) aboutSection() {
	Card(h.T("about.title"), h.T("about.desc"), func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(SpaceSM)).Children(func() {
				ui.Text(h.meta.AppName).Style(StyleSectionTitle)
				ui.Show(func() bool { return h.updState.Get().CurrentVersion != "" }, func() {
					ui.Badge(func() string { return h.updState.Get().CurrentVersion })
				})
				ui.Spacer()
				if h.meta.RepoURL != "" {
					ui.Link(h.T("about.github"), h.meta.RepoURL)
				}
			})
			summary := h.meta.Summary
			if summary == "" {
				summary = h.T("app.summary")
			}
			if summary != "" {
				ui.Text(summary).Style(StyleMuted)
			}
		})

		ui.Divider()

		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(h.T("about.ecosystem")).Style(
					s.FontSize(13),
					s.FontWeight(s.Medium),
					s.TextColor(s.Palette.Text),
				)
				ui.Text(h.T("about.ecosystemDesc")).Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				)
			})
			eco := func(name, desc, url string) ui.Element {
				return ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					ui.Link(name, url)
					ui.Text(desc).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			}
			eco("Lite-Kit", h.T("about.kitDesc"), "https://github.com/11ximi/Lite-Kit")
			eco("Lite-App-Template", h.T("about.templateDesc"), "https://github.com/11ximi/Lite-App-Template")
		})
	})
}

func (h *Host) collectCommands() []CommandAction {
	var out []CommandAction
	for _, f := range h.features {
		feat := f
		title := feat.Title(h)
		out = append(out, CommandAction{
			Item: command.Item{
				ID:       "nav." + feat.ID(),
				Title:    h.T("palette.goTo", title),
				Detail:   h.T("palette.categoryPages"),
				Keywords: feat.ID() + " " + title,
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
				Title:    h.T("palette.openSettings"),
				Detail:   h.T("palette.categorySystem"),
				Keywords: "preferences config options settings",
			},
			Run: func() { h.Navigate(routeSettings) },
		},
		CommandAction{
			Item: command.Item{
				ID:       "sys.check-updates",
				Title:    h.T("palette.checkUpdates"),
				Detail:   h.T("palette.categorySystem"),
				Keywords: "upgrade version release update",
			},
			Run: func() {
				if h.updates.State().Phase == UpdReady {
					h.updates.Relaunch()
					return
				}
				h.updates.CheckNow(true)
			},
		},
	)
	return out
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
