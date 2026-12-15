package framework

import (
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// paletteState holds the Ctrl+K command palette's reactive state.
type paletteState struct {
	open     *ui.Signal[bool]
	query    *ui.Signal[string]
	category *ui.Signal[string] // "", "pages", "commands", "system"
}

func newPaletteState() *paletteState {
	return &paletteState{
		open:     ui.NewSignal(false),
		query:    ui.NewSignal(""),
		category: ui.NewSignal(""),
	}
}

type paletteEntry struct {
	ID       string
	Title    string
	Detail   string
	Keywords string
	Category string
	Disabled bool
	run      func()
}

func equalPaletteEntries(a, b []paletteEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Title != b[i].Title ||
			a[i].Detail != b[i].Detail || a[i].Category != b[i].Category ||
			a[i].Disabled != b[i].Disabled {
			return false
		}
	}
	return true
}

func paletteCategoryFor(id string) string {
	switch {
	case strings.HasPrefix(id, "nav."):
		return "pages"
	case strings.HasPrefix(id, "sys."):
		return "system"
	default:
		return "commands"
	}
}

func paletteIcon(category string) *ui.SVG {
	switch category {
	case "pages":
		return Icons.Home()
	case "system":
		return Icons.Settings()
	default:
		return Icons.Command()
	}
}

// filterPalette returns entries matching the query and category, ranking word
// prefix matches before plain substring matches.
func filterPalette(entries []paletteEntry, query, category string) []paletteEntry {
	q := strings.ToLower(strings.TrimSpace(query))
	type scored struct {
		entry paletteEntry
		score int
	}
	var out []scored
	for _, e := range entries {
		if category != "" && e.Category != category {
			continue
		}
		if q != "" {
			title := strings.ToLower(e.Title)
			hay := title + " " + strings.ToLower(e.Keywords) + " " + strings.ToLower(e.Detail)
			terms := strings.Fields(q)
			ok := true
			score := 0
			for _, term := range terms {
				if !strings.Contains(hay, term) {
					ok = false
					break
				}
				switch {
				case strings.HasPrefix(title, term):
					score += 40
				case strings.Contains(title, term):
					score += 20
				default:
					score += 5
				}
			}
			if !ok {
				continue
			}
			out = append(out, scored{e, score})
			continue
		}
		out = append(out, scored{e, 0})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	result := make([]paletteEntry, len(out))
	for i, s := range out {
		result[i] = s.entry
	}
	return result
}

// buildPalette renders the centered Tern-inspired command palette: a search
// header, category chips, a grouped result list and a keyboard hint footer.
func (h *Host) buildPalette(actions []CommandAction) {
	entries := make([]paletteEntry, 0, len(actions))
	for _, a := range actions {
		if a.Item.ID == "" {
			continue
		}
		entries = append(entries, paletteEntry{
			ID:       a.Item.ID,
			Title:    a.Item.Title,
			Detail:   a.Item.Detail,
			Keywords: a.Item.Keywords,
			Category: paletteCategoryFor(a.Item.ID),
			Disabled: a.Item.Disabled,
			run:      a.Run,
		})
	}

	ui.Dialog(h.palette.open, func(panel ui.Element) {
		panel.Label(h.T("palette.label")).Style(
			s.Width(620),
			s.Height(572),
			s.MaxWidth(s.Percent(100)),
			s.MaxHeight(s.Percent(100)),
			s.Padding(0),
			s.Gap(0),
			s.Radius(RadiusLG+2),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		)

		shown := ui.NewSignalFunc([]paletteEntry(nil), equalPaletteEntries).OwnedWrite()
		chosen := ui.NewSignal("").OwnedWrite()

		var in *ui.TextInputElement
		var list *ui.ListElement[paletteEntry, string]

		pick := func(id string) {
			if id == "" {
				return
			}
			for _, e := range entries {
				if e.ID == id && !e.Disabled {
					h.palette.open.Set(false)
					h.palette.query.Set("")
					h.palette.category.Set("")
					if e.run != nil {
						e.run()
					}
					return
				}
			}
		}

		step := func(delta int) {
			items := shown.Peek()
			if len(items) == 0 {
				return
			}
			cur := chosen.Peek()
			idx := 0
			for i, e := range items {
				if e.ID == cur {
					idx = i
					break
				}
			}
			next := idx + delta
			if next < 0 {
				next = 0
			}
			if next >= len(items) {
				next = len(items) - 1
			}
			chosen.Set(items[next].ID)
			if list != nil {
				list.ScrollTo(next, 0)
			}
		}

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0)).Children(func() {
			// Header: search field + esc chip.
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(12, 14),
				s.Gap(10),
				s.Align(s.Center),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				Icon(Icons.Search(), 16).Style(s.TextColor(s.Palette.TextMuted))
				field := ui.Box().Style(s.Grow(1))
				field.Children(func() {
					in = ui.TextInput(h.palette.query).Placeholder(h.T("palette.placeholder")).OnSubmit(func() {
						pick(chosen.Peek())
					})
					in.Label(h.T("palette.searchLabel")).Role(ui.RoleComboBox).Focus()
					in.AutoComplete(ui.AutoCompleteList).HasPopup(ui.PopupListBox)
					in.Style(s.Width(s.Fill), s.Height(30), s.FontSize(14), s.Background(s.Transparent), s.BorderWidth(0), s.PaddingX(0))
				})
				field.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods != 0 {
						return false
					}
					switch k.Key {
					case ui.KeyDown:
						step(1)
					case ui.KeyUp:
						step(-1)
					case ui.KeyPageDown:
						step(8)
					case ui.KeyPageUp:
						step(-8)
					default:
						return false
					}
					return true
				})
				ui.Text("esc").Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.Background(s.Palette.Background),
					s.Padding(2, 7),
					s.Radius(6),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				)
			})

			// Category tabs.
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(8, 12, 4, 12),
				s.Gap(6),
				s.Align(s.Center),
			).Children(func() {
				type tab struct{ id, label string }
				tabs := []tab{{"", h.T("palette.tabAll")}}
				present := map[string]bool{}
				for _, e := range entries {
					present[e.Category] = true
				}
				if present["pages"] {
					tabs = append(tabs, tab{"pages", h.T("palette.tabPages")})
				}
				if present["commands"] {
					tabs = append(tabs, tab{"commands", h.T("palette.tabCommands")})
				}
				if present["system"] {
					tabs = append(tabs, tab{"system", h.T("palette.tabSystem")})
				}
				for _, tb := range tabs {
					t := tb
					ui.ButtonBase().Label(t.label).OnClick(func() {
						h.palette.category.Set(t.id)
					}).Style(
						s.Padding(5, 10),
						s.Radius(7),
						s.FontSize(12),
						s.FontWeight(s.Medium),
						s.Background(func() s.Color {
							if h.palette.category.Get() == t.id {
								return s.Palette.SurfacePressed
							}
							return s.Transparent
						}),
						s.TextColor(func() s.Color {
							if h.palette.category.Get() == t.id {
								return s.Palette.Text
							}
							return s.Palette.TextMuted
						}),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
					).Children(func() {
						ui.Text(t.label)
					})
				}
			})

			// Results list / empty state.
			ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
				ui.Text(h.T("palette.empty")).Role(ui.RoleStatus).Style(
					s.Padding(16, 18),
					s.FontSize(13),
					s.TextColor(s.Palette.TextMuted),
				)
			})
			list = ui.List(shown, func(e paletteEntry) string { return e.ID }, func(e paletteEntry, row ui.ListRow) {
				row.Element().OnClick(func() { pick(e.ID) }).Disabled(e.Disabled)
				if e.Detail != "" {
					row.Element().Description(e.Detail)
				}
				ui.Effect(func() {
					if row.Selected() && in != nil {
						in.ActiveDescendant(row.Element())
					}
				})
				ui.Row().Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Gap(12),
					s.MinWidth(0),
				).Children(func() {
					ui.Box().Style(
						s.Size(28, 28),
						s.Radius(8),
						s.Background(s.Palette.Background),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						Icon(paletteIcon(e.Category), 14).Style(s.TextColor(s.Palette.TextMuted))
					})
					ui.Text(e.Title).Style(
						s.FontSize(13),
						s.FontWeight(s.Medium),
						s.TextColor(s.Palette.Text),
						s.SingleLine(true),
						s.Grow(1),
					)
					if e.Detail != "" {
						ui.Text(e.Detail).Style(
							s.FontSize(11),
							s.TextColor(s.Palette.TextMuted),
							s.SingleLine(true),
						)
					}
				})
			}).Select(chosen).RowLabel(func(e paletteEntry) string { return e.Title }).
				RowStyle(s.Of(
					s.Direction(s.Horizontal),
					s.Align(s.Center),
					s.Gap(10),
					s.Padding(6, 10),
					s.Radius(RadiusMD),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.Checked(s.Background(s.Palette.SurfacePressed)),
				)).KeepFocus()
			list.RowHeight(46)
			if in != nil {
				in.Controls(list.Element)
			}
			ui.Effect(func() {
				if chosen.Get() == "" && in != nil {
					in.ActiveDescendant(ui.Element{})
				}
			})
			list.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(6, 8))
			ui.Effect(func() {
				q := h.palette.query.Get()
				cat := h.palette.category.Get()
				ui.Untrack(func() struct{} {
					matches := filterPalette(entries, q, cat)
					shown.Set(matches)
					cur := chosen.Peek()
					found := false
					for _, m := range matches {
						if m.ID == cur && !m.Disabled {
							found = true
							break
						}
					}
					if !found {
						next := ""
						for _, m := range matches {
							if !m.Disabled {
								next = m.ID
								break
							}
						}
						chosen.Set(next)
					}
					return struct{}{}
				})
			})

			// Footer keyboard hints.
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(8, 14),
				s.Gap(14),
				s.Align(s.Center),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				keyHint := func(keys, label string) ui.Element {
					return ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(keys).Style(
							s.FontSize(11),
							s.TextColor(s.Palette.TextMuted),
							s.Background(s.Palette.Background),
							s.Padding(2, 6),
							s.Radius(5),
							s.BorderWidth(1),
							s.BorderColor(s.Palette.Border),
						)
						ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					})
				}
				keyHint("↑↓", h.T("palette.hintNavigate"))
				keyHint("Enter", h.T("palette.hintRun"))
				ui.Spacer()
				keyHint("esc", h.T("palette.hintClose"))
			})
		})
	})
}
