//go:build !windows

package ui

import "fyne.io/fyne/v2"

// hideFromTaskbar is only implemented on Windows.
func hideFromTaskbar(fyne.Window) {}
