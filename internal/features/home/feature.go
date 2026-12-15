// Package home provides the Claude Desktop-inspired starter landing page.
// Replace or expand it with your application's own home experience.
package home

import (
	"github.com/11ximi/Lite-App-Template/internal/framework"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature is the default landing page registered into the desktop shell.
type Feature struct {
	prompt *ui.Signal[string]
}

// New creates the Home feature.
func New() *Feature { return &Feature{prompt: ui.NewSignal("")} }

func (*Feature) ID() string                     { return "home" }
func (*Feature) Title(h *framework.Host) string { return h.T("nav.home") }
func (*Feature) Icon() *ui.SVG                  { return framework.Icons.Home() }

func (f *Feature) View(h *framework.Host) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.MaxWidth(760),
			s.AlignSelf(s.Center),
			s.Padding(48, 32, 40, 32),
			s.Gap(16),
			s.Align(s.Center),
		).Children(func() {
			// Brand mark + greeting, echoing Claude Desktop's centered home.
			ui.Box().Style(
				s.Size(44, 44),
				s.Radius(framework.RadiusLG),
				s.Background(s.Palette.Accent),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				framework.Icon(framework.Icons.Sparkles(), 22).Style(s.TextColor(s.Palette.AccentText))
			})
			ui.Text(h.T("home.title", h.Meta().AppName)).Style(
				s.FontSize(28),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.TextAlign(s.Center),
			)
			ui.Text(h.T("home.subtitle")).Style(
				framework.StyleMuted,
				s.FontSize(14),
				s.TextAlign(s.Center),
				s.MaxWidth(540),
			)

			openSearch := func() {
				h.OpenCommandPaletteWithQuery(f.prompt.Peek())
				f.prompt.Set("")
			}
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxWidth(640),
				s.Padding(14),
				s.Gap(10),
				s.Radius(framework.RadiusLG),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
					framework.Icon(framework.Icons.Search(), 16).Style(s.TextColor(s.Palette.TextMuted))
					ui.TextInput(f.prompt).Placeholder(h.T("home.placeholder")).OnSubmit(openSearch).Label(h.T("home.placeholder")).Style(s.Grow(1), s.Height(30), s.FontSize(14), s.Background(s.Transparent), s.BorderWidth(0), s.PaddingX(0))
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(h.T("home.hint")).Style(framework.StyleCaption)
					ui.Spacer()
					ui.PrimaryButton(h.T("home.openPalette")).Style(framework.StylePrimaryButton).OnClick(openSearch)
				})
			})

			// Suggestion tiles: equal width and height.
			ui.Row().Style(s.Width(s.Fill), s.MaxWidth(640), s.Gap(10), s.Align(s.Start)).Children(func() {
				framework.SuggestionCard(h, h.T("home.workspaceTitle"), h.T("home.workspaceDesc"), framework.Icons.Box(), "demo")
				framework.SuggestionCard(h, h.T("home.settingsTitle"), h.T("home.settingsDesc"), framework.Icons.Settings(), "settings")
				framework.SuggestionCard(h, h.T("home.paletteTitle"), h.T("home.paletteDesc"), framework.Icons.Command(), "")
			})
		})
	})
}
