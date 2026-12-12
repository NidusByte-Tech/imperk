//go:build windows

package ui

import (
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

var (
	user32            = syscall.NewLazyDLL("user32.dll")
	getCursorPos      = user32.NewProc("GetCursorPos")
	releaseCapture    = user32.NewProc("ReleaseCapture")
	postMessage       = user32.NewProc("PostMessageW")
	getWindowRect     = user32.NewProc("GetWindowRect")
	setWindowPos      = user32.NewProc("SetWindowPos")
	monitorFromWindow = user32.NewProc("MonitorFromWindow")
	getMonitorInfo    = user32.NewProc("GetMonitorInfoW")
)

type winRect struct{ left, top, right, bottom int32 }

// runWithHWND calls fn with the window's native handle on the main thread.
func runWithHWND(window fyne.Window, fn func(hwnd uintptr)) {
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return
	}
	native.RunNative(func(context any) {
		if win, ok := context.(driver.WindowsWindowContext); ok && win.HWND != 0 {
			fn(win.HWND)
		}
	})
}

// beginWindowMove hands the drag to Windows, as if the user had grabbed a
// title bar. Windows then moves the window until the button is released.
func beginWindowMove(window fyne.Window, _ *dragState) {
	runWithHWND(window, func(hwnd uintptr) {
		var pointer struct{ x, y int32 }
		if success, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&pointer))); success == 0 {
			return
		}
		const wmNCLButtonDown, htCaption = 0x00A1, 2
		point := uintptr(uint16(pointer.x)) | uintptr(uint16(pointer.y))<<16
		releaseCapture.Call()
		postMessage.Call(hwnd, wmNCLButtonDown, htCaption, point)
	})
}

// dragWindow has nothing to do: Windows runs the move itself.
func dragWindow(fyne.Window, *dragState) {}

// placeWindowTopCenter moves the window to the top edge of its monitor's
// work area, centred horizontally.
func placeWindowTopCenter(window fyne.Window) {
	runWithHWND(window, func(hwnd uintptr) {
		var rect winRect
		if success, _, _ := getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); success == 0 {
			return
		}
		const monitorDefaultToNearest = 2
		monitor, _, _ := monitorFromWindow.Call(hwnd, monitorDefaultToNearest)
		info := struct {
			size          uint32
			monitor, work winRect
			flags         uint32
		}{}
		info.size = uint32(unsafe.Sizeof(info))
		if monitor == 0 {
			return
		}
		if success, _, _ := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); success == 0 {
			return
		}
		width := rect.right - rect.left
		x := info.work.left + (info.work.right-info.work.left-width)/2
		y := info.work.top
		const swpNoSize, swpNoZOrder, swpNoActivate = 0x0001, 0x0004, 0x0010
		setWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
	})
}
