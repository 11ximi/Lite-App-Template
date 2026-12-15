// Package demo is a reference vertical-slice Feature demonstrating idiomatic
// MyGo 1.0 reactive state, SearchField filtering, Command Palette integration,
// and Feature-owned Settings. Delete this package when starting your real app.
package demo

import (
	"fmt"
	"strings"

	"github.com/11ximi/Lite-App-Template/internal/framework"
	"github.com/11ximi/Lite-Kit/uikit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

type taskItem struct {
	ID    string
	Title string
	Done  bool
}

// Feature implements framework.Feature, framework.CommandProvider,
// framework.SettingsProvider, and framework.BadgeFeature.
type Feature struct {
	query     *ui.Signal[string]
	draft     *ui.Signal[string]
	showDone  *ui.Signal[bool]
	items     *ui.Signal[[]taskItem]
	nextSeq   int
}

// New constructs the Demo feature with sample starter items.
func New() *Feature {
	return &Feature{
		query:    ui.NewSignal(""),
		draft:    ui.NewSignal(""),
		showDone: ui.NewSignal(true),
		items: ui.NewSignalFunc([]taskItem{
			{ID: "1", Title: "Run `make init` to personalize app identity", Done: false},
			{ID: "2", Title: "Add your first module under internal/features/", Done: false},
			{ID: "3", Title: "Configure MYGO_UPDATER_PRIVATE_KEY in GitHub Secrets", Done: false},
		}, equalTasks),
		nextSeq: 4,
	}
}

func (*Feature) ID() string    { return "demo" }
func (*Feature) Title() string { return "Workspace" }
func (*Feature) Icon() *ui.SVG { return uikit.Icons.Box() }

func (f *Feature) Badge() string {
	open := 0
	for _, it := range f.items.Get() {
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
				Title:    "Workspace: Add Sample Item",
				Detail:   "Workspace",
				Keywords: "new task item",
			},
			Run: func() {
				f.addItem("New item from Command Palette")
				h.Navigate(f.ID())
				h.Toast("Added sample item")
			},
		},
	}
}

func (f *Feature) SettingsView(_ *framework.Host) {
	uikit.SettingsSection("Workspace Demo", "Example of a feature contributing its own settings card.", func() {
		ui.Field("Completed items", func() {
			ui.Switch(f.showDone, "Show completed items in the workspace list")
		})
	})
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
			if q != "" && !strings.Contains(strings.ToLower(it.Title), q) {
				continue
			}
			out = append(out, it)
		}
		return out
	}, equalTasks)

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(uikit.StyleContentColumn).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(uikit.SpaceSM)).Children(func() {
				ui.Text("Workspace").Style(uikit.StylePageTitle)
				ui.Spacer()
				ui.SearchField(f.query).Style(s.Width(220))
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(uikit.SpaceSM)).Children(func() {
				ui.TextInput(f.draft).Placeholder("Add a quick item…").OnSubmit(func() {
					f.submitDraft(h)
				}).Style(s.Grow(1))
				ui.PrimaryButton("Add").OnClick(func() {
					f.submitDraft(h)
				})
			})

			ui.Column().Style(uikit.StyleCard).Children(func() {
				ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
					ui.Text("No matching items.").Style(uikit.StyleMuted)
				}, func() {
					ui.For(filtered, func(it taskItem) string { return it.ID }, func(it taskItem) {
						id := it.ID
						doneSig := ui.NewSignal(it.Done)
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(uikit.SpaceSM)).Children(func() {
							ui.Checkbox(doneSig, it.Title).OnChange(func() {
								f.toggleItem(id, doneSig.Get())
							})
							ui.Spacer()
							ui.Button("Remove").OnClick(func() {
								f.removeItem(id)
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
	h.SetStatus("Added: " + text)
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
