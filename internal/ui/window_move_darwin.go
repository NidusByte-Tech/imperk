//go:build darwin && cgo

package ui

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#include <stdint.h>

// Cocoa screen coordinates have their origin at the bottom left.
static void pcCursor(double *x, double *y) {
	NSPoint p = [NSEvent mouseLocation];
	*x = p.x;
	*y = p.y;
}

static void pcOrigin(uintptr_t handle, double *x, double *y) {
	NSRect frame = [(NSWindow *)(void *)handle frame];
	*x = frame.origin.x;
	*y = frame.origin.y;
}

static void pcSetOrigin(uintptr_t handle, double x, double y) {
	[(NSWindow *)(void *)handle setFrameOrigin:NSMakePoint(x, y)];
}

// Place the window at the top of its screen's visible area, centred.
static void pcTopCenter(uintptr_t handle) {
	NSWindow *window = (NSWindow *)(void *)handle;
	NSScreen *screen = window.screen ? window.screen : [NSScreen mainScreen];
	NSRect visible = screen.visibleFrame;
	NSRect frame = window.frame;
	[window setFrameTopLeftPoint:NSMakePoint(NSMidX(visible) - frame.size.width / 2, NSMaxY(visible))];
}
*/
import "C"

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

func runWithNSWindow(window fyne.Window, fn func(handle C.uintptr_t)) {
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return
	}
	native.RunNative(func(context any) {
		if win, ok := context.(driver.MacWindowContext); ok && win.NSWindow != 0 {
			fn(C.uintptr_t(win.NSWindow))
		}
	})
}

// beginWindowMove records where the cursor and window are as a drag starts.
func beginWindowMove(window fyne.Window, state *dragState) {
	runWithNSWindow(window, func(handle C.uintptr_t) {
		var cx, cy, wx, wy C.double
		C.pcCursor(&cx, &cy)
		C.pcOrigin(handle, &wx, &wy)
		*state = dragState{active: true, cursorX: float64(cx), cursorY: float64(cy), windowX: float64(wx), windowY: float64(wy)}
	})
}

// dragWindow moves the window by how far the cursor has moved since the
// drag started.
func dragWindow(window fyne.Window, state *dragState) {
	if !state.active {
		return
	}
	runWithNSWindow(window, func(handle C.uintptr_t) {
		var cx, cy C.double
		C.pcCursor(&cx, &cy)
		C.pcSetOrigin(handle, C.double(state.windowX+float64(cx)-state.cursorX), C.double(state.windowY+float64(cy)-state.cursorY))
	})
}

// placeWindowTopCenter moves the window to the top of its screen, centred.
func placeWindowTopCenter(window fyne.Window) {
	runWithNSWindow(window, func(handle C.uintptr_t) { C.pcTopCenter(handle) })
}
