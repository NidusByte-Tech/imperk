package ui

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// manualMotion holds the latest animation so a test can move it by hand.
type manualMotion struct{ tick func(float32) }

func (m *manualMotion) animate(_ time.Duration, _ fyne.AnimationCurve, _ bool, tick func(float32)) func() {
	m.tick = tick
	return func() {}
}
func (m *manualMotion) after(time.Duration, func()) func() { return func() {} }

func withManualMotion(t *testing.T) *manualMotion {
	motion := &manualMotion{}
	previousDriver, previousEnabled := motionDriver, animationsEnabled
	motionDriver, animationsEnabled = motion, func() bool { return true }
	t.Cleanup(func() { motionDriver, animationsEnabled = previousDriver, previousEnabled })
	return motion
}

func TestSteppedDigitsRoll(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	d.minutes.setValue(30)
	motion := withManualMotion(t)
	field := d.minutes.field
	render := test.TempWidgetRenderer(t, field).(*digitFieldRenderer)
	field.Resize(field.MinSize())

	test.Tap(findNamedControl(d.window.Content(), "Increase minutes"))
	if d.minutes.value != 31 || motion.tick == nil {
		t.Fatalf("the + button did not roll: value %d", d.minutes.value)
	}
	motion.tick(0)
	rest := render.text.Position().Y
	motion.tick(0.5)
	if render.outgoing.Hidden || render.outgoing.Text != "30" || render.text.Text != "31" {
		t.Fatalf("mid-roll shows %q leaving and %q arriving", render.outgoing.Text, render.text.Text)
	}
	if !(render.outgoing.Position().Y < render.text.Position().Y && render.text.Position().Y < rest) {
		t.Fatal("a growing value must roll upward")
	}
	motion.tick(1)
	if !render.outgoing.Hidden || render.text.Color != current.ink {
		t.Fatal("the roll did not settle")
	}

	wheel(field, -scrollStep)
	motion.tick(0.5)
	if render.outgoing.Text != "31" || render.outgoing.Position().Y <= render.text.Position().Y {
		t.Fatal("a shrinking value must roll downward")
	}
	motion.tick(1)

	// Typing changes the value at once, and a step at a limit does not roll.
	d.minutes.setValue(59)
	test.Tap(findNamedControl(d.window.Content(), "Increase minutes"))
	if field.roll.direction != 0 {
		t.Fatal("a step that cannot move the value rolled")
	}
}

func findNamedControl(root fyne.CanvasObject, name string) *scheduleControl {
	var found *scheduleControl
	walkContents(root, func(object fyne.CanvasObject) {
		if control, ok := object.(*scheduleControl); ok && control.AccessibilityLabel() == name {
			found = control
		}
	})
	return found
}
