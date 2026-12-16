package ui

import (
	"runtime"

	"fyne.io/fyne/v2"
)

// scrollStep is how far the wheel moves for one value: one notch of a mouse
// wheel, which Fyne reports as 10 on macOS and 25 elsewhere. Trackpads send
// smaller amounts, which add up.
var scrollStep = map[bool]float32{true: 10, false: 25}[runtime.GOOS == "darwin"]

// Scrolled steps the value with the mouse wheel: up raises it, down lowers it.
func (f *digitField) Scrolled(event *fyne.ScrollEvent) {
	f.scroll += event.Scrolled.DY
	steps := int(f.scroll / scrollStep)
	if steps == 0 {
		return
	}
	f.scroll -= float32(steps) * scrollStep
	steps = max(-5, min(5, steps)) // a fast spin moves a few at a time
	f.commit()
	f.step(steps)
}
