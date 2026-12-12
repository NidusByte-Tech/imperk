//go:build !windows && !((darwin || linux) && cgo)

package ui

import "fyne.io/fyne/v2"

// Without a native window layer (no cgo, or an unsupported platform) windows
// keep the position the system gives them.

func beginWindowMove(fyne.Window, *dragState) {}

func dragWindow(fyne.Window, *dragState) {}

func placeWindowTopCenter(fyne.Window) {}
