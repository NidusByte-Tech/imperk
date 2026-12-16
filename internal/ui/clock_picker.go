package ui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// digitField is a two-digit number box that accepts typing. Clicking it
// selects the value, so the first digit replaces it; arrow keys step it.
type digitField struct {
	widget.BaseWidget
	value, minimum, maximum int
	name                    string
	width                   float32
	bare                    bool // drawn inside a shared box
	onChange                func(int)
	onFocus                 func(bool)

	focused, hovered bool
	fresh            bool    // value selected; the next digit replaces it
	buffer           string  // digits typed since focus
	scroll           float32 // wheel movement not yet turned into a step
	roll             digitRoll
}

func newDigitField(name string, value, minimum, maximum int, changed func(int)) *digitField {
	f := &digitField{name: name, value: value, minimum: minimum, maximum: maximum, width: 50, onChange: changed}
	f.ExtendBaseWidget(f)
	return f
}

func (f *digitField) AccessibilityLabel() string { return f.name }
func (f *digitField) Cursor() desktop.Cursor     { return desktop.TextCursor }
func (f *digitField) MouseIn(*desktop.MouseEvent) {
	f.hovered = true
	f.Refresh()
}
func (f *digitField) MouseMoved(*desktop.MouseEvent) {}
func (f *digitField) MouseOut() {
	f.hovered = false
	f.Refresh()
}

func (f *digitField) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(f); c != nil {
		c.Focus(f)
	}
}

func (f *digitField) FocusGained() {
	f.focused, f.fresh, f.buffer = true, true, ""
	if f.onFocus != nil {
		f.onFocus(true)
	}
	f.Refresh()
}

func (f *digitField) FocusLost() {
	f.focused = false
	f.commit()
	if f.onFocus != nil {
		f.onFocus(false)
	}
}

func (f *digitField) TypedRune(r rune) {
	if !unicode.IsDigit(r) {
		return
	}
	if f.fresh || len(f.buffer) >= 2 {
		f.buffer = string(r)
	} else {
		f.buffer += string(r)
	}
	f.fresh = false
	if v, err := strconv.Atoi(f.buffer); err == nil && v >= f.minimum && v <= f.maximum {
		f.set(v)
	}
	f.Refresh()
}

func (f *digitField) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeyBackspace, fyne.KeyDelete:
		if f.fresh {
			f.buffer, f.fresh = "", false
		} else if f.buffer != "" {
			f.buffer = f.buffer[:len(f.buffer)-1]
		}
		f.Refresh()
	case fyne.KeyUp:
		f.step(1)
	case fyne.KeyDown:
		f.step(-1)
	case fyne.KeyReturn, fyne.KeyEnter:
		f.commit()
		f.fresh = true
		f.Refresh()
	case fyne.KeyEscape:
		f.buffer, f.fresh = "", true
		f.Refresh()
	}
}

// step moves the value by delta and rolls the digits to it. The wheel, the
// arrow keys, and the − and + buttons step; typing does not.
func (f *digitField) step(delta int) {
	previous := f.display()
	f.buffer, f.fresh = "", true
	if f.setValue(f.value+delta) && f.display() != previous {
		f.startRoll(previous, delta)
	}
}

// setValue clamps and stores a value, reporting whether it changed.
func (f *digitField) setValue(value int) bool {
	value = max(f.minimum, min(f.maximum, value))
	changed := f.value != value
	f.set(value)
	f.Refresh()
	return changed
}

func (f *digitField) set(value int) {
	if f.value == value {
		return
	}
	f.value = value
	if f.onChange != nil {
		f.onChange(value)
	}
}

// commit turns what was typed into a valid value.
func (f *digitField) commit() {
	if f.buffer != "" {
		if v, err := strconv.Atoi(f.buffer); err == nil {
			f.set(max(f.minimum, min(f.maximum, v)))
		}
	}
	f.buffer = ""
	f.Refresh()
}

func (f *digitField) display() string {
	if f.focused && !f.fresh {
		return f.buffer
	}
	return fmt.Sprintf("%02d", f.value)
}

func (f *digitField) CreateRenderer() fyne.WidgetRenderer {
	box := canvas.NewRectangle(current.field)
	box.CornerRadius = radiusField
	box.StrokeWidth = 1
	ring := canvas.NewRectangle(color.Transparent)
	ring.CornerRadius = radiusField + 3
	ring.StrokeWidth = 3
	selection := canvas.NewRectangle(withAlpha(current.accent, 90))
	selection.CornerRadius = 3
	text := textLine("", sizeNumeric, current.ink, true)
	text.TextStyle = fyne.TextStyle{Monospace: true}
	caret := canvas.NewRectangle(current.accent)
	outgoing := newOutgoingDigits()
	r := &digitFieldRenderer{f: f, box: box, ring: ring, selection: selection, text: text, outgoing: outgoing, caret: caret}
	r.objects = []fyne.CanvasObject{ring, box, selection, outgoing, text, caret}
	r.Refresh()
	return r
}

type digitFieldRenderer struct {
	f                           *digitField
	box, ring, selection, caret *canvas.Rectangle
	text, outgoing              *canvas.Text
	objects                     []fyne.CanvasObject
}

func (r *digitFieldRenderer) MinSize() fyne.Size {
	if r.f.bare {
		return fyne.NewSize(r.f.width, 34)
	}
	return fyne.NewSize(r.f.width, 34)
}
func (r *digitFieldRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *digitFieldRenderer) Destroy()                     {}

func (r *digitFieldRenderer) Layout(size fyne.Size) {
	r.box.Resize(size)
	r.ring.Resize(size.AddWidthHeight(6, 6))
	r.ring.Move(fyne.NewPos(-3, -3))
	textSize := r.text.MinSize()
	r.text.Resize(textSize)
	base := fyne.NewPos((size.Width-textSize.Width)/2, (size.Height-textSize.Height)/2)
	r.placeRoll(base)
	r.selection.Resize(textSize.AddWidthHeight(4, -4))
	r.selection.Move(base.AddXY(-2, 2))
	r.caret.Resize(fyne.NewSize(1.5, 18))
	r.caret.Move(fyne.NewPos(base.X+textSize.Width+1, (size.Height-18)/2))
}

func (r *digitFieldRenderer) Refresh() {
	f := r.f
	r.text.Text = f.display()
	r.text.Color = current.ink
	r.box.FillColor, r.box.StrokeColor = current.field, current.fieldStroke
	if f.hovered {
		r.box.StrokeColor = withAlpha(current.ink, 48)
	}
	r.ring.StrokeColor = color.Transparent
	if f.focused && !f.bare {
		r.box.StrokeColor = current.accent
		r.ring.StrokeColor = withAlpha(current.accent, 56)
	}
	if f.bare {
		r.box.FillColor, r.box.StrokeColor = color.Transparent, color.Transparent
	}
	r.selection.Hidden = !(f.focused && f.fresh)
	r.caret.Hidden = !(f.focused && !f.fresh)
	r.colorRoll()
	r.Layout(f.Size())
	r.outgoing.Refresh()
	r.text.Refresh()
	r.box.Refresh()
	r.ring.Refresh()
	r.selection.Refresh()
	r.caret.Refresh()
}

// numberStepper is a labelled digit field with − and + buttons.
type numberStepper struct {
	value   int
	field   *digitField
	digits  *canvas.Text // kept for tests: mirrors the shown digits
	readout fyne.CanvasObject
	content *fyne.Container
}

func newNumberStepper(label string, value, limit int, changed func()) *numberStepper {
	s := &numberStepper{value: value}
	s.digits = textLine(fmt.Sprintf("%02d", value), sizeNumeric, ink, true)
	name, heading := strings.ToLower(T(label)), strings.ToUpper(T(label))
	if language == languageTurkish {
		name, heading = strings.ToLowerSpecial(unicode.TurkishCase, T(label)), strings.ToUpperSpecial(unicode.TurkishCase, T(label))
	}
	s.field = newDigitField(T(label), value, 0, limit, func(v int) {
		s.value = v
		s.digits.Text = fmt.Sprintf("%02d", v)
		if changed != nil {
			changed()
		}
	})
	s.readout = s.field
	down := newRoundControl("minus", Tf("Decrease %s", name), func() { s.field.step(-1) })
	up := newRoundControl("plus", Tf("Increase %s", name), func() { s.field.step(1) })
	caption := textLine(heading, 9.5, current.muted, true)
	s.content = container.New(layout.NewCustomPaddedVBoxLayout(4),
		container.NewCenter(caption),
		container.NewCenter(container.New(layout.NewCustomPaddedHBoxLayout(7), container.NewCenter(down), s.field, container.NewCenter(up))),
	)
	return s
}

// setValue clamps and shows a value, reporting whether it changed.
func (s *numberStepper) setValue(value int) bool {
	return s.field.setValue(value)
}

// clockInput is a single box holding hour and minute fields, with an AM/PM
// choice when the 12-hour format is active.
type clockInput struct {
	hour, minute *digitField
	box, ring    *canvas.Rectangle
	content      fyne.CanvasObject
}

func (d *Desktop) newClockInput() *clockInput {
	in := &clockInput{}
	twelve := d.uses12Hour()
	hourValue, hourMin, hourMax := d.clockHour, 0, 23
	if twelve {
		hourValue, hourMin, hourMax = to12Hour(d.clockHour), 1, 12
	}
	changed := func() {
		hour := in.hour.value
		if twelve {
			hour = from12Hour(hour, d.clockHour >= 12)
		}
		d.clockHour, d.clockMinute = hour, in.minute.value
		d.showError("")
		d.refreshEstimate()
	}
	in.hour = newDigitField(T("Hours"), hourValue, hourMin, hourMax, func(int) { changed() })
	in.minute = newDigitField(T("Minutes"), d.clockMinute, 0, 59, func(int) { changed() })
	for _, field := range []*digitField{in.hour, in.minute} {
		field.bare, field.width = true, 32
		field.onFocus = func(bool) { in.refreshFocus() }
	}
	in.box = canvas.NewRectangle(current.field)
	in.box.CornerRadius = 11
	in.box.StrokeWidth = 1
	in.box.StrokeColor = current.fieldStroke
	in.ring = canvas.NewRectangle(color.Transparent)
	in.ring.CornerRadius = 14
	in.ring.StrokeWidth = 3
	colon := textLine(":", sizeNumeric, current.muted, true)
	colon.TextStyle = fyne.TextStyle{Monospace: true}
	fields := inset(container.New(layout.NewCustomPaddedHBoxLayout(0), in.hour, container.NewCenter(colon), in.minute), 1, 6)
	boxed := container.NewStack(container.New(layout.NewCustomPaddedLayout(-3, -3, -3, -3), in.ring), in.box, fields)
	parts := []fyne.CanvasObject{container.NewCenter(textLine(T("Local time"), sizeBody, current.muted, false)), boxed}
	if twelve {
		period := segmented([]string{T("AM"), T("PM")}, boolIndex(d.clockHour >= 12), func(index int) {
			d.clockHour = from12Hour(to12Hour(d.clockHour), index == 1)
			d.showError("")
			d.refreshEstimate()
		})
		parts = append(parts, container.NewCenter(container.New(layout.NewGridWrapLayout(fyne.NewSize(96, 34)), period)))
	}
	in.content = container.New(layout.NewCustomPaddedHBoxLayout(10), parts...)
	return in
}

func (in *clockInput) refreshFocus() {
	in.box.StrokeColor, in.ring.StrokeColor = current.fieldStroke, color.Transparent
	if in.hour.focused || in.minute.focused {
		in.box.StrokeColor, in.ring.StrokeColor = current.accent, withAlpha(current.accent, 56)
	}
	in.box.Refresh()
	in.ring.Refresh()
}

func to12Hour(hour int) int {
	if h := hour % 12; h != 0 {
		return h
	}
	return 12
}

func from12Hour(hour int, pm bool) int {
	hour %= 12
	if pm {
		hour += 12
	}
	return hour
}
