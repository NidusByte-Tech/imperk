package ui

import (
	"fyne.io/fyne/v2"

	"github.com/NidusByte-Tech/imperk/assets"
)

// trayIcon is a template image, which macOS tints to suit the menu bar.
func trayIcon() fyne.Resource { return assets.TemplateMicroIcon() }
