//go:build windows

package ui

import "fyne.io/fyne/v2"

var (
	getWindowLong = user32.NewProc("GetWindowLongW")
	setWindowLong = user32.NewProc("SetWindowLongW")
	showWindow    = user32.NewProc("ShowWindow")
)

const (
	wsExToolWindow = 0x00000080
	wsExAppWindow  = 0x00040000
)

// gwlExStyle is -20, the index of a window's extended style.
const gwlExStyle = ^uintptr(19)

// hideFromTaskbar takes a shown window out of the taskbar and Alt+Tab, leaving
// the tray icon to stand for it.
func hideFromTaskbar(window fyne.Window) {
	runWithHWND(window, hideHandleFromTaskbar)
}

func hideHandleFromTaskbar(hwnd uintptr) {
	style, _, _ := getWindowLong.Call(hwnd, gwlExStyle)
	wanted := style&^wsExAppWindow | wsExToolWindow
	if wanted == style {
		return
	}
	// The taskbar only notices the change when the window is shown again.
	const swHide, swShowNA = 0, 8
	showWindow.Call(hwnd, swHide)
	setWindowLong.Call(hwnd, gwlExStyle, wanted)
	showWindow.Call(hwnd, swShowNA)
}
