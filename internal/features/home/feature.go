// Package home provides the starter overview feature. Replace or expand it
// with your application's landing dashboard.
package home

import (
	"github.com/11ximi/Lite-App-Template/internal/framework"
	"github.com/11ximi/Lite-Kit/uikit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature is the default landing page registered into the desktop shell.
type Feature struct{}

// New creates the Home feature.
func New() *Feature { return &Feature{} }

func (*Feature) ID() string     { return "home" }
func (*Feature) Title() string  { return "Home" }
func (*Feature) Icon() *ui.SVG  { return uikit.Icons.Home() }

func (*Feature) View(h *framework.Host) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(uikit.StyleContentColumn).Children(func() {
			ui.Text("Welcome").Style(uikit.StylePageTitle)
			ui.Text("Add new isolated modules under internal/features/ and register them in internal/app/app.go.").Style(uikit.StyleMuted)

			ui.Column().Style(uikit.StyleCard).Children(func() {
				ui.Text("Quick Actions").Style(uikit.StyleSectionTitle)
				ui.Row().Style(s.Gap(uikit.SpaceSM)).Children(func() {
					ui.PrimaryButton("Open Command Palette").OnClick(func() {
						h.OpenCommandPalette()
					})
					ui.Button("Open Workspace Demo").OnClick(func() {
						h.Navigate("demo")
					})
					ui.Button("Open Settings").OnClick(func() {
						h.Navigate("settings")
					})
				})
			})
		})
	})
}
