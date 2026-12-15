package framework

import (
	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icons exposes the template's curated SVG icons behind one adapter file so
// switching icon providers stays a one-file change.
var Icons = struct {
	Home         func() *ui.SVG
	Settings     func() *ui.SVG
	Box          func() *ui.SVG
	Search       func() *ui.SVG
	Sparkles     func() *ui.SVG
	Command      func() *ui.SVG
	Plus         func() *ui.SVG
	Trash        func() *ui.SVG
	Folder       func() *ui.SVG
	Download     func() *ui.SVG
	Refresh      func() *ui.SVG
	Info         func() *ui.SVG
	ExternalLink func() *ui.SVG
	Sliders      func() *ui.SVG
	Close        func() *ui.SVG
	Check        func() *ui.SVG
}{
	Home:         lucide.Home,
	Settings:     lucide.Settings,
	Box:          lucide.Box,
	Search:       lucide.Search,
	Sparkles:     lucide.Sparkles,
	Command:      lucide.Command,
	Plus:         lucide.Plus,
	Trash:        lucide.Trash2,
	Folder:       lucide.Folder,
	Download:     lucide.Download,
	Refresh:      lucide.RefreshCw,
	Info:         lucide.Info,
	ExternalLink: lucide.ExternalLink,
	Sliders:      lucide.Sliders,
	Close:        lucide.X,
	Check:        lucide.Check,
}

// Icon renders an SVG icon at the given square DIP size (16 when size <= 0),
// inheriting the current text color unless styled otherwise.
func Icon(svg *ui.SVG, size float32) ui.Element {
	if size <= 0 {
		size = 16
	}
	return ui.Icon(svg).Style(s.Width(size), s.Height(size))
}
