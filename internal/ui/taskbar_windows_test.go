//go:build windows

package ui

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestHideFromTaskbarMakesAToolWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	class, err := syscall.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	// Like the widget: undecorated, always on top, and asking for a taskbar
	// button. It sits off screen so that nothing appears during the test.
	const popupStyle, topmost = 0x80000000, 0x00000008
	window, _, err := user32.NewProc("CreateWindowExW").Call(wsExAppWindow|topmost, uintptr(unsafe.Pointer(class)), 0,
		popupStyle, ^uintptr(9999), 0, 100, 60, 0, 0, 0, 0)
	if window == 0 {
		t.Fatalf("create test window: %v", err)
	}
	defer user32.NewProc("DestroyWindow").Call(window)

	for range 2 { // the widget is shown many times
		hideHandleFromTaskbar(window)
		style, _, _ := getWindowLong.Call(window, gwlExStyle)
		if style&wsExToolWindow == 0 || style&wsExAppWindow != 0 {
			t.Fatalf("extended style = %#x, want a tool window without a taskbar button", style)
		}
		if style&topmost == 0 {
			t.Fatal("the window is no longer always on top")
		}
		if visible, _, _ := user32.NewProc("IsWindowVisible").Call(window); visible == 0 {
			t.Fatal("the window was left hidden")
		}
	}
}
