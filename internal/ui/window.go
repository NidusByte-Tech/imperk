package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func createWindow(app fyne.App, title string) fyne.Window {
	if driver, ok := app.Driver().(desktop.Driver); ok {
		window := driver.CreateSplashWindow()
		window.SetTitle(title)
		window.SetIcon(app.Icon())
		return window
	}
	return app.NewWindow(title)
}

func (d *Desktop) quit() {
	if d.closing {
		return
	}
	d.closing = true
	d.Close()
	if d.engine != nil {
		d.engine.Close()
	}
	d.app.Quit()
}

func (d *Desktop) windowButtons(window fyne.Window) (*scheduleControl, *scheduleControl) {
	minimize := newIconControl("minus", T("Minimize to system tray"), window.Hide)
	close := newIconControl("x", T("Quit and cancel any scheduled action"), d.quit)
	return minimize, close
}

// titleBar returns the draggable title with the extra controls and the
// window buttons, plus every control so they can change color.
func (d *Desktop) titleBar(window fyne.Window, title string, extras ...*scheduleControl) (fyne.CanvasObject, []*scheduleControl) {
	minimize, close := d.windowButtons(window)
	controls := append(append([]*scheduleControl{}, extras...), minimize, close)
	objects := make([]fyne.CanvasObject, len(controls))
	for i, control := range controls {
		objects[i] = control
	}
	row := container.New(layout.NewCustomPaddedHBoxLayout(2), objects...)
	positioned := container.New(layout.NewCustomPaddedLayout(7, 7, 0, 0), row)
	heading, text, mark := newWindowTitleText(window, title)
	d.titleText, d.titleMark = text, mark
	return container.NewBorder(nil, nil, nil, positioned, heading), controls
}

// windowDragArea moves its borderless window when dragged. Windows hands the
// move to the system; macOS and Linux follow the global cursor from where
// the drag started, so the window does not jitter as it moves under it.
// fitToContent sizes a window to its content's height at the given width.
// Wrapping text only knows its height once it has a width, so the content
// is laid out at that width first and then measured again.
func fitToContent(window fyne.Window, content fyne.CanvasObject, width float32) {
	height := content.MinSize().Height
	for i := 0; i < 2; i++ {
		content.Resize(fyne.NewSize(width, height))
		height = content.MinSize().Height
	}
	window.Resize(fyne.NewSize(width, height))
}

type windowDragArea struct {
	widget.BaseWidget
	window  fyne.Window
	content fyne.CanvasObject
	drag    dragState
}

// dragState remembers where a drag started, in screen coordinates.
type dragState struct {
	active                             bool
	cursorX, cursorY, windowX, windowY float64
}

func newWindowTitle(window fyne.Window, title string) *windowDragArea {
	area, _, _ := newWindowTitleText(window, title)
	return area
}

// newWindowTitleText is the title bar heading: the Imperk mark and a title.
// It returns both so the caller can recolor them over an overlay.
func newWindowTitleText(window fyne.Window, title string) (*windowDragArea, *canvas.Text, *canvas.Image) {
	text := textLine(title, sizeCardTitle, current.ink, true)
	mark := brandMark(20, current.ink)
	return newWindowDragArea(window, container.New(layout.NewCustomPaddedHBoxLayout(8), container.NewCenter(mark),
		container.NewCenter(text))), text, mark
}

func newWindowDragArea(window fyne.Window, content fyne.CanvasObject) *windowDragArea {
	area := &windowDragArea{window: window, content: content}
	area.ExtendBaseWidget(area)
	return area
}

func (h *windowDragArea) MouseDown(event *desktop.MouseEvent) {
	if event.Button == desktop.MouseButtonPrimary {
		beginWindowMove(h.window, &h.drag)
	}
}

func (h *windowDragArea) MouseUp(*desktop.MouseEvent) { h.drag.active = false }

func (h *windowDragArea) Dragged(*fyne.DragEvent) { dragWindow(h.window, &h.drag) }

func (h *windowDragArea) DragEnd() { h.drag.active = false }

func (h *windowDragArea) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(inset(h.content, 0, 4))
}
