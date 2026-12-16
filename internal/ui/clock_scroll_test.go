package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func wheel(field *digitField, dy float32) {
	field.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, dy)})
}

func TestMouseWheelStepsTheDuration(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	d.minutes.setValue(30)
	wheel(d.minutes.field, scrollStep) // one notch up
	if d.minutes.value != 31 {
		t.Fatalf("one notch up: minutes = %d, want 31", d.minutes.value)
	}
	wheel(d.minutes.field, -3*scrollStep)
	if d.minutes.value != 28 {
		t.Fatalf("three notches down: minutes = %d, want 28", d.minutes.value)
	}
	for range 3 { // a trackpad sends small amounts that add up: 0.4 of a notch
		wheel(d.minutes.field, scrollStep*0.4)
	}
	if d.minutes.value != 29 {
		t.Fatalf("trackpad: minutes = %d, want 29", d.minutes.value)
	}
	d.seconds.setValue(1)
	wheel(d.seconds.field, -5*scrollStep)
	if d.seconds.value != 0 {
		t.Fatalf("seconds = %d, want to stop at 0", d.seconds.value)
	}
	d.hours.setValue(22)
	wheel(d.hours.field, 5*scrollStep)
	if d.hours.value != 23 {
		t.Fatalf("hours = %d, want to stop at 23", d.hours.value)
	}
}

func TestMouseWheelStepsTheClockTime(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	d.changeSettings(func(s *Settings) { s.TimeFormat = timeFormat24 })
	test.Tap(findControl(d.window.Content(), "At a clock time"))
	hour, minute := d.clockHour, d.clockMinute
	wheel(d.clockIn.hour, -scrollStep)
	wheel(d.clockIn.minute, -2*scrollStep)
	if d.clockHour != hour-1 || d.clockMinute != minute-2 {
		t.Fatalf("clock = %02d:%02d, want %02d:%02d", d.clockHour, d.clockMinute, hour-1, minute-2)
	}
}

// The window sends the wheel to the field under the pointer.
func TestMouseWheelReachesTheFieldUnderThePointer(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	d.minutes.setValue(10)
	field := d.minutes.field
	position := fyne.CurrentApp().Driver().AbsolutePositionForObject(field)
	position = position.Add(fyne.NewPos(field.Size().Width/2, field.Size().Height/2))
	test.Scroll(d.window.Canvas(), position, 0, scrollStep)
	if d.minutes.value != 11 {
		t.Fatalf("minutes = %d, want 11", d.minutes.value)
	}
}

func TestHoursStopAt23(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	d.hours.setValue(23)
	d.hours.setValue(24) // the + button
	d.hours.field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	test.Type(d.hours.field, "99")
	d.hours.field.commit()
	if d.hours.value != 23 {
		t.Fatalf("hours = %d, want at most 23", d.hours.value)
	}
}
