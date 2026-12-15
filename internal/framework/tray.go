package framework

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"

	"github.com/11ximi/lite-kit/appkit"
	"github.com/egoist/mygo"
)

func (h *Host) setupTray() {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             h.meta.Slug,
		Icon:           defaultTrayIconPNG(),
		IconIsTemplate: true,
		ToolTip:        h.meta.AppName,
		Menu:           h.buildTrayMenu(),
	})
	if err != nil {
		h.Logger().Warn("system tray unavailable", "err", err)
		return
	}
	h.tray = tray
}

func (h *Host) refreshTrayMenu() {
	if h.tray == nil {
		return
	}
	h.tray.SetMenu(h.buildTrayMenu())
}

func (h *Host) buildTrayMenu() *mygo.Menu {
	items := []*mygo.MenuItem{
		{
			ID:    "show",
			Label: "Show " + h.meta.AppName,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				if h.win != nil {
					h.win.Show()
					h.win.Focus()
				}
			},
		},
		{
			ID:    "settings",
			Label: "Settings…",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				h.Navigate(routeSettings)
				if h.win != nil {
					h.win.Show()
					h.win.Focus()
				}
			},
		},
	}

	st := h.updState.Peek()
	if st.Supported {
		items = append(items, mygo.Separator())
		if st.Phase == appkit.PhaseReady {
			items = append(items, &mygo.MenuItem{
				ID:    "update",
				Label: fmt.Sprintf("Restart to Update (%s)", st.NextVersion),
				Click: func(*mygo.MenuItem, *mygo.Window) {
					h.updater.Relaunch()
				},
			})
		} else {
			items = append(items, &mygo.MenuItem{
				ID:       "update",
				Label:    "Check for Updates…",
				Disabled: st.Phase == appkit.PhaseChecking || st.Phase == appkit.PhaseDownloading,
				Click: func(*mygo.MenuItem, *mygo.Window) {
					h.updater.CheckNow(true)
				},
			})
		}
	}

	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{
			ID:    "quit",
			Label: "Quit " + h.meta.AppName,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				h.quitting = true
				mygo.App.Quit()
			},
		},
	)
	return mygo.NewMenu(items)
}

// defaultTrayIconPNG generates a crisp 16x16 monochrome template PNG (three
// vertical Lite bars) in pure Go so tray support works immediately without
// binary icon assets. Replace with your own embedded PNG when branding the app.
func defaultTrayIconPNG() []byte {
	const size = 16
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	ink := color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	bars := [][2]int{{3, 5}, {7, 9}, {11, 13}}
	for _, b := range bars {
		for y := 3; y <= 12; y++ {
			for x := b[0]; x <= b[1]; x++ {
				img.SetNRGBA(x, y, ink)
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
