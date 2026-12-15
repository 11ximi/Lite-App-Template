// Package demo is a reference vertical-slice Feature demonstrating idiomatic
// MyGo 1.0 reactive state, SearchField filtering, Command Palette integration,
// and Feature-owned Settings. Delete this package when starting your real app.
package demo

import (
	"fmt"
	"strings"

	"github.com/11ximi/Lite-App-Template/internal/framework"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

type taskItem struct {
	ID       string
	Title    string
	TitleKey string // built-in sample items translate through this key
	Done     bool
}

// Feature implements framework.Feature, framework.CommandProvider,
// framework.SettingsProvider, and framework.BadgeFeature.
type Feature struct {
	query    *ui.Signal[string]
	draft    *ui.Signal[string]
	showDone *ui.Signal[bool]
	items    *ui.Signal[[]taskItem]
	nextSeq  int
}

// New constructs the Demo feature with sample starter items.
func New() *Feature {
	return &Feature{
		query:    ui.NewSignal(""),
		draft:    ui.NewSignal(""),
		showDone: ui.NewSignal(true),
		items: ui.NewSignalFunc([]taskItem{
			{ID: "1", TitleKey: "demo.itemInit1"},
			{ID: "2", TitleKey: "demo.itemInit2"},
			{ID: "3", TitleKey: "demo.itemInit3"},
		}, equalTasks),
		nextSeq: 4,
	}
}

func (*Feature) ID() string                       { return "demo" }
func (f *Feature) Title(h *framework.Host) string { return h.T("nav.workspace") }
func (*Feature) Icon() *ui.SVG                    { return framework.Icons.Box() }

func (f *Feature) Badge() string {
	open := 0
	for _, it := range f.items.Peek() {
		if !it.Done {
			open++
		}
	}
	if open == 0 {
		return ""
	}
	return fmt.Sprintf("%d", open)
}

func (f *Feature) Commands(h *framework.Host) []framework.CommandAction {
	return []framework.CommandAction{
		{
			Item: command.Item{
				ID:       "demo.add-sample",
				Title:    h.T("demo.commandTitle"),
				Detail:   h.T("demo.commandDetail"),
				Keywords: "new task item add workspace",
			},
			Run: func() {
				f.addItem(h.T("demo.itemNew"))
				h.Navigate(f.ID())
				h.Toast(h.T("demo.toastAdded"))
			},
		},
	}
}

func (f *Feature) SettingsView(h *framework.Host) {
	framework.SettingsSection(h.T("demo.settingsTitle"), h.T("demo.settingsDesc"), func() {
		framework.SettingSwitch(h.T("demo.settingsShowDone"), h.T("demo.settingsShowDoneDesc"), f.showDone)
	})
}

func (f *Feature) itemTitle(h *framework.Host, it taskItem) string {
	if it.TitleKey != "" {
		return h.T(it.TitleKey)
	}
	return it.Title
}

func (f *Feature) View(h *framework.Host) {
	filtered := ui.NewMemoFunc(func() []taskItem {
		q := strings.ToLower(strings.TrimSpace(f.query.Get()))
		showDone := f.showDone.Get()
		var out []taskItem
		for _, it := range f.items.Get() {
			if !showDone && it.Done {
				continue
			}
			title := it.Title
			if it.TitleKey != "" {
				title = h.T(it.TitleKey)
			}
			if q != "" && !strings.Contains(strings.ToLower(title), q) {
				continue
			}
			out = append(out, it)
		}
		return out
	}, equalTasks)

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(framework.StyleContentColumn).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(framework.SpaceSM)).Children(func() {
				ui.Column().Style(s.Gap(framework.SpaceXS), s.Grow(1)).Children(func() {
					ui.Text(h.T("nav.workspace")).Style(framework.StylePageTitle)
					ui.Text(h.T("demo.subtitle")).Style(framework.StyleMuted)
				})
				ui.SearchField(f.query).Label(h.T("demo.search")).Style(framework.StyleInput, s.Width(220))
			})

			// Composer-like add row.
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(8),
				s.Gap(framework.SpaceSM),
				s.Align(s.Center),
				s.Radius(framework.RadiusLG),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				framework.Icon(framework.Icons.Plus(), 16).Style(s.TextColor(s.Palette.TextMuted))
				ui.TextInput(f.draft).Placeholder(h.T("demo.placeholder")).OnSubmit(func() {
					f.submitDraft(h)
				}).Style(s.Grow(1), s.Height(30), s.FontSize(13), s.Background(s.Transparent), s.BorderWidth(0), s.PaddingX(0))
				ui.PrimaryButton(h.T("demo.add")).Style(framework.StylePrimaryButton).OnClick(func() {
					f.submitDraft(h)
				})
			})

			ui.Column().Style(framework.StyleCard, s.Padding(8)).Children(func() {
				ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
					ui.Text(h.T("demo.empty")).Style(framework.StyleMuted, s.Padding(12))
				}, func() {
					ui.For(filtered, func(it taskItem) string { return it.ID }, func(it taskItem) {
						id := it.ID
						doneSig := ui.NewSignal(it.Done)
						ui.Row().Style(
							s.Width(s.Fill),
							s.Align(s.Center),
							s.Gap(10),
							s.Padding(9, 12),
							s.Radius(framework.RadiusMD),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
						).Children(func() {
							ui.Checkbox(doneSig, f.itemTitle(h, it)).OnChange(func() {
								f.toggleItem(id, doneSig.Get())
							})
							ui.Spacer()
							ui.ButtonBase().Label(h.T("demo.remove")).OnClick(func() {
								f.removeItem(id)
							}).Style(
								s.Padding(6, 8),
								s.Radius(framework.RadiusSM),
								s.Hover(s.Background(s.Palette.SurfacePressed)),
								s.TextColor(s.Palette.TextMuted),
							).Children(func() {
								framework.Icon(framework.Icons.Trash(), 14)
							})
						})
					})
				})
			})
		})
	})
}

func (f *Feature) submitDraft(h *framework.Host) {
	text := strings.TrimSpace(f.draft.Get())
	if text == "" {
		return
	}
	f.addItem(text)
	f.draft.Set("")
	h.SetStatus(h.T("demo.statusAdded", text))
}

func (f *Feature) addItem(title string) {
	id := fmt.Sprintf("%d", f.nextSeq)
	f.nextSeq++
	f.items.Update(func(cur []taskItem) []taskItem {
		next := make([]taskItem, len(cur), len(cur)+1)
		copy(next, cur)
		return append(next, taskItem{ID: id, Title: title})
	})
}

func (f *Feature) toggleItem(id string, done bool) {
	f.items.Update(func(cur []taskItem) []taskItem {
		next := make([]taskItem, len(cur))
		copy(next, cur)
		for i := range next {
			if next[i].ID == id {
				next[i].Done = done
				break
			}
		}
		return next
	})
}

func (f *Feature) removeItem(id string) {
	f.items.Update(func(cur []taskItem) []taskItem {
		next := make([]taskItem, 0, len(cur))
		for _, it := range cur {
			if it.ID != id {
				next = append(next, it)
			}
		}
		return next
	})
}

func equalTasks(a, b []taskItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
