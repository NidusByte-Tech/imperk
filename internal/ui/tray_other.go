//go:build !windows && !darwin

package ui

import (
	"fyne.io/fyne/v2"

	"github.com/NidusByte-Tech/imperk/assets"
)

// trayIcon is white: Linux panels are dark on most desktops.
func trayIcon() fyne.Resource { return assets.MicroIcon(white) }
