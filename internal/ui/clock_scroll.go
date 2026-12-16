package ui

import "fyne.io/fyne/v2"

// scrollStep is how far the wheel moves for one value: one notch of a mouse
// wheel. Trackpads send smaller amounts, which add up.
const scrollStep = 10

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
