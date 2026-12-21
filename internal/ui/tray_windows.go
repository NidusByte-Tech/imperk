package ui

import (
	"fyne.io/fyne/v2"
	"golang.org/x/sys/windows/registry"

	"github.com/NidusByte-Tech/imperk/assets"
)

// trayIcon follows the taskbar, which has its own light or dark setting
// apart from apps: Obsidian on a light taskbar, white on a dark one.
func trayIcon() fyne.Resource {
	if taskbarIsLight() {
		return assets.MicroIcon(obsidian)
	}
	return assets.MicroIcon(white)
}

func taskbarIsLight() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	light, _, err := key.GetIntegerValue("SystemUsesLightTheme")
	return err == nil && light == 1
}
