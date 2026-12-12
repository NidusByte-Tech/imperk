//go:build linux && cgo

package ui

/*
#cgo LDFLAGS: -lX11 -lXrandr
#include <X11/Xlib.h>
#include <X11/extensions/Xrandr.h>
#include <stdint.h>

// A connection of our own: any X client may move a top-level window.
static Display *pcDisplay(void) {
	static Display *display = NULL;
	if (display == NULL) {
		display = XOpenDisplay(NULL);
	}
	return display;
}

static int pcCursor(int *x, int *y) {
	Display *d = pcDisplay();
	if (d == NULL) return 0;
	Window root, child;
	int wx, wy;
	unsigned int mask;
	return XQueryPointer(d, DefaultRootWindow(d), &root, &child, x, y, &wx, &wy, &mask);
}

// The window's position on the root window, ignoring the window manager's frame.
static int pcOrigin(uintptr_t window, int *x, int *y) {
	Display *d = pcDisplay();
	if (d == NULL) return 0;
	Window child;
	return XTranslateCoordinates(d, (Window)window, DefaultRootWindow(d), 0, 0, x, y, &child);
}

static void pcMove(uintptr_t window, int x, int y) {
	Display *d = pcDisplay();
	if (d == NULL) return;
	XMoveWindow(d, (Window)window, x, y);
	XFlush(d);
}

// Place the window at the top of the monitor it is on, centred.
static void pcTopCenter(uintptr_t window) {
	Display *d = pcDisplay();
	if (d == NULL) return;
	XWindowAttributes attributes;
	if (!XGetWindowAttributes(d, (Window)window, &attributes)) return;
	int wx = 0, wy = 0;
	pcOrigin(window, &wx, &wy);
	int centerX = wx + attributes.width / 2, centerY = wy + attributes.height / 2;

	int left = 0, top = 0, width = DisplayWidth(d, DefaultScreen(d));
	int count = 0;
	XRRMonitorInfo *monitors = XRRGetMonitors(d, DefaultRootWindow(d), True, &count);
	for (int i = 0; monitors != NULL && i < count; i++) {
		XRRMonitorInfo m = monitors[i];
		if (centerX >= m.x && centerX < m.x + m.width && centerY >= m.y && centerY < m.y + m.height) {
			left = m.x; top = m.y; width = m.width;
			break;
		}
		if (m.primary) {
			left = m.x; top = m.y; width = m.width;
		}
	}
	if (monitors != NULL) XRRFreeMonitors(monitors);
	pcMove(window, left + (width - attributes.width) / 2, top);
}
*/
import "C"

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// runWithX11Window calls fn with the X11 window. Under Wayland the compositor
// decides window positions, so nothing happens there.
func runWithX11Window(window fyne.Window, fn func(handle C.uintptr_t)) {
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return
	}
	native.RunNative(func(context any) {
		if win, ok := context.(driver.X11WindowContext); ok && win.WindowHandle != 0 {
			fn(C.uintptr_t(win.WindowHandle))
		}
	})
}

// beginWindowMove records where the cursor and window are as a drag starts.
func beginWindowMove(window fyne.Window, state *dragState) {
	runWithX11Window(window, func(handle C.uintptr_t) {
		var cx, cy, wx, wy C.int
		if C.pcCursor(&cx, &cy) == 0 || C.pcOrigin(handle, &wx, &wy) == 0 {
			return
		}
		*state = dragState{active: true, cursorX: float64(cx), cursorY: float64(cy), windowX: float64(wx), windowY: float64(wy)}
	})
}

// dragWindow moves the window by how far the cursor has moved since the
// drag started.
func dragWindow(window fyne.Window, state *dragState) {
	if !state.active {
		return
	}
	runWithX11Window(window, func(handle C.uintptr_t) {
		var cx, cy C.int
		if C.pcCursor(&cx, &cy) == 0 {
			return
		}
		C.pcMove(handle, C.int(state.windowX+float64(cx)-state.cursorX), C.int(state.windowY+float64(cy)-state.cursorY))
	})
}

// placeWindowTopCenter moves the window to the top of its monitor, centred.
func placeWindowTopCenter(window fyne.Window) {
	runWithX11Window(window, func(handle C.uintptr_t) { C.pcTopCenter(handle) })
}
