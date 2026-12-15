package framework

import (
	"encoding/hex"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spacing, radius and control metrics for this template's Claude
// Desktop-inspired look.
const (
	SpaceXS float32 = 4
	SpaceSM float32 = 8
	SpaceMD float32 = 12
	SpaceLG float32 = 16
	SpaceXL float32 = 24

	RadiusSM float32 = 8
	RadiusMD float32 = 10
	RadiusLG float32 = 14

	ControlHeight float32 = 34
	SidebarWidth  float32 = 248
)

// AccentPreset is one selectable accent color option in Settings.
type AccentPreset struct {
	ID     string
	Hex    string // light-theme accent
	HexAlt string // dark-theme accent
}

// AccentPresets lists the built-in accent colors. "terracotta" is the default
// Claude Desktop-inspired accent.
var AccentPresets = []AccentPreset{
	{ID: "terracotta", Hex: "#C15F3C", HexAlt: "#D97757"},
	{ID: "amber", Hex: "#B7791F", HexAlt: "#D9A441"},
	{ID: "sage", Hex: "#4F7A57", HexAlt: "#7FA987"},
	{ID: "ocean", Hex: "#2F6F95", HexAlt: "#6BA3C7"},
	{ID: "plum", Hex: "#7B5AA6", HexAlt: "#A98BCF"},
	{ID: "rose", Hex: "#B04A6A", HexAlt: "#D486A2"},
}

// customAccent accepts opaque RGB only. Empty means invalid or a preset ID.
func customAccent(value string) string {
	value = strings.TrimSpace(value)
	if len(value) != 7 || value[0] != '#' {
		return ""
	}
	if _, err := hex.DecodeString(value[1:]); err != nil {
		return ""
	}
	return strings.ToUpper(value)
}

// AccentPresetByID resolves a preset or custom RGB color, defaulting to terracotta.
func AccentPresetByID(id string) AccentPreset {
	for _, p := range AccentPresets {
		if p.ID == id {
			return p
		}
	}
	if color := customAccent(id); color != "" {
		return AccentPreset{ID: color, Hex: color, HexAlt: color}
	}
	return AccentPresets[0]
}

// templateLightTheme returns the light theme with the given accent preset.
func templateLightTheme(accentID string) *ui.Theme {
	t := *ui.LightTheme()
	t.Background = s.Hex("#FAF9F5")
	t.Surface = s.Hex("#FFFFFF")
	t.SurfaceHover = s.Hex("#F5F3EC")
	t.SurfacePressed = s.Hex("#EAE5D9")
	t.Border = s.Hex("#E6E1D4")
	t.BorderStrong = s.Hex("#CFC8B7")
	t.Text = s.Hex("#1F1E1D")
	t.TextMuted = s.Hex("#6E6A61")
	// Selection doubles as the sidebar surface token for this design.
	t.Selection = s.Hex("#F0EEE6")
	t.Danger = s.Hex("#B5332C")
	t.Warning = s.Hex("#A16A1B")
	t.Success = s.Hex("#3F7A52")
	t.Inverse = s.Hex("#1F1E1D")
	t.InverseText = s.Hex("#FAF9F5")
	t.Scrollbar = s.Hex("#D8D2C4")
	t.Radius = RadiusMD
	t.FontSize = 14
	t.Spacing = 4
	applyAccent(&t, AccentPresetByID(accentID).Hex, false)
	return &t
}

// templateDarkTheme returns the dark theme with the given accent preset.
func templateDarkTheme(accentID string) *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = s.Hex("#262624")
	t.Surface = s.Hex("#30302E")
	t.SurfaceHover = s.Hex("#3A3936")
	t.SurfacePressed = s.Hex("#454440")
	t.Border = s.Hex("#3E3D39")
	t.BorderStrong = s.Hex("#55534E")
	t.Text = s.Hex("#F2F0EB")
	t.TextMuted = s.Hex("#A7A39A")
	t.Selection = s.Hex("#1F1E1D")
	t.Danger = s.Hex("#E06C63")
	t.Warning = s.Hex("#D9A441")
	t.Success = s.Hex("#6FB58A")
	t.Inverse = s.Hex("#F2F0EB")
	t.InverseText = s.Hex("#1F1E1D")
	t.Scrollbar = s.Hex("#4A4843")
	t.Radius = RadiusMD
	t.FontSize = 14
	t.Spacing = 4
	applyAccent(&t, AccentPresetByID(accentID).HexAlt, true)
	return &t
}

func applyAccent(t *ui.Theme, hex string, dark bool) {
	accent := s.Hex(hex)
	mixWith := s.Hex("#000000")
	if dark {
		mixWith = s.Hex("#FFFFFF")
	}
	t.Accent = accent
	t.AccentHover = accent.Mix(mixWith, 0.12)
	t.AccentPressed = accent.Mix(mixWith, 0.22)
	t.Focus = accent
	if accentLuminance(hex) > 0.62 {
		t.AccentText = s.Hex("#1F1E1D")
	} else {
		t.AccentText = s.Hex("#FFFFFF")
	}
}

func accentLuminance(hex string) float64 {
	if len(hex) != 7 || hex[0] != '#' {
		return 0
	}
	r, errR := strconv.ParseInt(hex[1:3], 16, 32)
	g, errG := strconv.ParseInt(hex[3:5], 16, 32)
	b, errB := strconv.ParseInt(hex[5:7], 16, 32)
	if errR != nil || errG != nil || errB != nil {
		return 0
	}
	return (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 255
}

// Reusable style presets built on style.Palette so they follow light/dark themes.
var (
	// StylePage fills its container with the theme background.
	StylePage = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)

	// StyleContentColumn is the shared centered page content grid. Every page
	// uses the same max width and padding so cards line up across views.
	StyleContentColumn = s.Of(
		s.Width(s.Fill),
		s.MaxWidth(840),
		s.AlignSelf(s.Center),
		s.Padding(28, 32),
		s.Gap(SpaceLG),
	)

	// StyleCard frames a grouped block with the template's rounded surface look.
	StyleCard = s.Of(
		s.Width(s.Fill),
		s.Padding(16),
		s.Gap(12),
		s.Radius(RadiusLG),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)

	// StylePageTitle styles a top-level view heading.
	StylePageTitle = s.Of(
		s.FontSize(24),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
		s.LetterSpacing(-0.2),
	)

	// StyleSectionTitle styles a card or settings group heading.
	StyleSectionTitle = s.Of(
		s.FontSize(15),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)

	// StyleMuted styles secondary helper text and captions.
	StyleMuted = s.Of(
		s.FontSize(13),
		s.TextColor(s.Palette.TextMuted),
	)

	// StyleCaption styles small section labels and status text.
	StyleCaption = s.Of(
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.TextColor(s.Palette.TextMuted),
	)

	// StyleButton gives every secondary button the same height and radius.
	StyleButton = s.Of(
		s.Height(ControlHeight),
		s.PaddingX(14),
		s.Radius(RadiusMD),
		s.FontSize(13),
		s.FontWeight(s.Medium),
	)

	// StylePrimaryButton gives every primary button the same height and radius.
	StylePrimaryButton = s.Of(
		s.Height(ControlHeight),
		s.PaddingX(14),
		s.Radius(RadiusMD),
		s.FontSize(13),
		s.FontWeight(s.Medium),
	)

	// StyleInput gives text inputs and search fields a consistent height/radius.
	// Horizontal padding stays with the widget so SearchField keeps room for
	// its leading icon.
	StyleInput = s.Of(
		s.Height(ControlHeight),
		s.Radius(RadiusMD),
		s.FontSize(13),
	)
)

// Card renders a titled surface card. Pass an empty title for a card with no
// header or divider.
func Card(title, description string, children func()) ui.Element {
	return ui.Column().Style(StyleCard).Children(func() {
		if title != "" {
			ui.Column().Style(s.Gap(SpaceXS)).Children(func() {
				ui.Text(title).Style(StyleSectionTitle)
				if description != "" {
					ui.Text(description).Style(StyleMuted)
				}
			})
			if children != nil {
				ui.Divider()
			}
		}
		if children != nil {
			children()
		}
	})
}

// SettingsSection renders a titled settings card. Rows inside should use
// SettingRow/SettingSwitch so labels and controls align across every card.
func SettingsSection(title, description string, fields func()) ui.Element {
	return Card(title, description, func() {
		if fields != nil {
			ui.Column().Style(s.Width(s.Fill), s.Gap(SpaceMD)).Children(fields)
		}
	})
}

// SettingRow renders one settings row: title and description on the left,
// control on the right, aligned consistently across all cards.
func SettingRow(title, description string, control func()) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Gap(SpaceLG),
		s.Align(s.Center),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(13),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.Text),
			)
			if description != "" {
				ui.Text(description).Style(
					s.FontSize(12),
					s.TextColor(s.Palette.TextMuted),
				)
			}
		})
		if control != nil {
			ui.Row().Style(s.Gap(SpaceSM), s.Align(s.Center), s.Shrink(0)).Children(control)
		}
	})
}

// SettingSwitch renders a SettingRow with an accessible switch on the right.
func SettingSwitch(title, description string, on *ui.Signal[bool]) ui.Element {
	return SettingRow(title, description, func() {
		// An empty label makes Switch draw the track only (36x20), while
		// Label keeps the accessible name aligned with the row title.
		ui.Switch(on, "").Label(title)
	})
}

// SuggestionCard renders a clickable Claude-style suggestion tile on the Home
// page. An empty route opens the command palette instead.
func SuggestionCard(h *Host, title, description string, icon *ui.SVG, route string) ui.Element {
	size := ui.Current().Size()
	return ui.ButtonBase().Label(title).OnClick(func() {
		if route != "" {
			h.Navigate(route)
			return
		}
		h.OpenCommandPalette()
	}).Style(
		s.Grow(1),
		s.Basis(0),
		s.Height(88),
		s.Padding(14),
		s.When(func() bool { return size.Get().Width < 840 }, s.Padding(8)),
		s.Radius(RadiusLG),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.BorderStrong)),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Start)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				Icon(icon, 15).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
			})
			ui.Text(description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}
