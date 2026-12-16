package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

const (
	rollDuration = 220 * time.Millisecond
	rollTravel   = 9 // how far the digits slide, in pixels
)

// digitRoll animates a stepped value like an odometer: the old number slides
// out and fades while the new one slides in, upward when the value grows.
type digitRoll struct {
	from      string  // the number being replaced
	direction float32 // +1 growing, -1 shrinking, 0 at rest
	progress  float32
	stop      func()
}

func (f *digitField) startRoll(from string, delta int) {
	if f.roll.stop != nil {
		f.roll.stop()
	}
	f.roll = digitRoll{from: from, direction: 1}
	if delta < 0 {
		f.roll.direction = -1
	}
	f.roll.stop = animate(rollDuration, fyne.AnimationEaseOut, func(progress float32) {
		f.roll.progress = progress
		if progress >= 1 {
			f.roll.direction = 0
		}
		f.Refresh()
	})
}

// placeRoll positions the incoming and outgoing numbers for the animation.
func (r *digitFieldRenderer) placeRoll(base fyne.Position) {
	roll := r.f.roll
	r.outgoing.Hidden = roll.direction == 0
	if roll.direction == 0 {
		r.text.Move(base)
		return
	}
	p := roll.progress
	travel := rollTravel * roll.direction
	r.text.Move(base.AddXY(0, travel*(1-p)))
	r.outgoing.Text = roll.from
	r.outgoing.Resize(r.outgoing.MinSize())
	r.outgoing.Move(fyne.NewPos(base.X, base.Y-travel*p))
}

func (r *digitFieldRenderer) colorRoll() {
	roll := r.f.roll
	if roll.direction == 0 {
		return
	}
	// The fields do not clip, so the numbers fade before they leave the box.
	p := roll.progress
	r.text.Color = withAlpha(r.text.Color, uint8(255*clamp01((p-0.2)/0.8)))
	r.outgoing.Color = withAlpha(current.ink, uint8(255*clamp01(1-p/0.55)))
}

func newOutgoingDigits() *canvas.Text {
	text := textLine("", sizeNumeric, current.ink, true)
	text.TextStyle = fyne.TextStyle{Monospace: true}
	text.Hidden = true
	return text
}

func clamp01(value float32) float32 { return max(0, min(1, value)) }
