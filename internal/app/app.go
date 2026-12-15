// Package app wires application metadata and registered Feature modules into
// the reusable desktop framework. Add new features here—one line per feature.
package app

import (
	"github.com/11ximi/Lite-App-Template/internal/features/demo"
	"github.com/11ximi/Lite-App-Template/internal/features/home"
	"github.com/11ximi/Lite-App-Template/internal/framework"
)

// Metadata defines the app identity used across window, tray, settings, and paths.
// Run `make init NAME="Lite-Notes" MODULE="github.com/11ximi/Lite-Notes"` to customize.
var Metadata = framework.Metadata{
	AppName:    "Lite App",
	Slug:       "lite-app-template",
	Summary:    "", // leave empty to use the localized template description
	RepoURL:    "https://github.com/11ximi/Lite-App-Template",
	Width:      1100,
	Height:     720,
	MinWidth:   720,
	MinHeight:  500,
	EnableTray: true,
}

// RegisterFeatures returns the ordered feature modules mounted into the shell.
func RegisterFeatures() []framework.Feature {
	return []framework.Feature{
		home.New(),
		demo.New(),
	}
}

// Run launches the desktop application.
func Run() error {
	return framework.Run(Metadata, RegisterFeatures())
}
