package ui

import (
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer/assets"
)

// animationsEnabled reports whether transitions should play. Tests and the
// system's reduced-motion setting turn them off; the end state still applies.
var animationsEnabled = func() bool {
	app := fyne.CurrentApp()
	return app != nil && app.Settings().ShowAnimations()
}

// motion runs animations and delayed steps. The app uses Fyne's animation
// loop; the screenshot generator swaps in a virtual clock to record frames.
type motion interface {
	animate(duration time.Duration, curve fyne.AnimationCurve, repeat bool, tick func(float32)) (stop func())
	after(delay time.Duration, fn func()) (cancel func())
}

var motionDriver motion = fyneMotion{}

type fyneMotion struct{}

func (fyneMotion) animate(duration time.Duration, curve fyne.AnimationCurve, repeat bool, tick func(float32)) func() {
	animation := fyne.NewAnimation(duration, tick)
	animation.Curve = curve
	if repeat {
		animation.RepeatCount = fyne.AnimationRepeatForever
	}
	animation.Start()
	return animation.Stop
}

func (fyneMotion) after(delay time.Duration, fn func()) func() {
	stopped := false
	timer := time.AfterFunc(delay, func() {
		fyne.Do(func() {
			if !stopped {
				fn()
			}
		})
	})
	return func() {
		stopped = true
		timer.Stop()
	}
}

// animate runs tick from 0 to 1 over the duration on the Fyne main thread.
// Without animations, tick(1) runs at once. The returned stop function is
// safe to call more than once.
func animate(duration time.Duration, curve fyne.AnimationCurve, tick func(float32)) (stop func()) {
	if !animationsEnabled() || duration <= 0 {
		tick(1)
		return func() {}
	}
	return motionDriver.animate(duration, curve, false, tick)
}

// loop repeats a linear animation until stopped. Without animations it does
// nothing.
func loop(duration time.Duration, tick func(float32)) (stop func()) {
	if !animationsEnabled() {
		return func() {}
	}
	return motionDriver.animate(duration, fyne.AnimationLinear, true, tick)
}

// after runs fn on the main thread after a delay, or at once without
// animations. The returned function cancels it.
func after(delay time.Duration, fn func()) (cancel func()) {
	if !animationsEnabled() {
		fn()
		return func() {}
	}
	return motionDriver.after(delay, fn)
}

// revealAfter maps an animation's progress to a later, shorter fade, so
// text appears only once the backdrop behind it has mostly faded in.
func revealAfter(progress, start float32) float32 {
	return max(0, min(1, (progress-start)/(1-start)))
}

func lerp(from, to, progress float32) float32 { return from + (to-from)*progress }

func mixColor(from, to color.NRGBA, progress float32) color.NRGBA {
	mix := func(a, b uint8) uint8 { return uint8(math.Round(float64(lerp(float32(a), float32(b), progress)))) }
	return color.NRGBA{R: mix(from.R, to.R), G: mix(from.G, to.G), B: mix(from.B, to.B), A: mix(from.A, to.A)}
}

// roundedGradient draws a horizontal gradient clipped to a rounded rectangle
// with anti-aliased corners. The corner radius is a fraction of the height
// (the raster draws in device pixels); 0.5 or more makes a pill.
func roundedGradient(start, end func() color.NRGBA, radiusFraction float64) *canvas.Raster {
	return canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		r := math.Min(.5, radiusFraction) * float64(h)
		px, py := float64(x)+.5, float64(y)+.5
		cx := math.Max(r, math.Min(float64(w)-r, px))
		cy := math.Max(r, math.Min(float64(h)-r, py))
		dist := math.Hypot(px-cx, py-cy)
		coverage := math.Max(0, math.Min(1, r-dist+.5))
		if coverage == 0 {
			// Fyne picks the image type from the first pixel, so even a
			// transparent corner must be NRGBA.
			return color.NRGBA{}
		}
		t := float32(0)
		if w > 1 {
			t = float32(x) / float32(w-1)
		}
		c := mixColor(start(), end(), t)
		c.A = uint8(float64(c.A) * coverage)
		return c
	})
}

// iconImage renders a named icon in a color at a fixed size.
func iconImage(name string, shade color.Color, size float32) *canvas.Image {
	img := canvas.NewImageFromResource(assets.Icon(name, shade))
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSquareSize(size))
	return img
}

// pillButton is a button with a gradient (primary) or quiet glass (ghost)
// style, an icon, and a fixed rounded shape.
type pillButton struct {
	widget.Button
	iconName string
	primary  bool
	hovered  bool
	focused  bool
	// danger draws the ghost button's icon in red.
	danger bool
	// inverted is the white button on the red "cancelled" screen.
	inverted bool
}

func newPrimaryButton(label, icon string, tapped func()) *pillButton {
	b := &pillButton{iconName: icon, primary: true}
	b.Text, b.OnTapped = label, tapped
	b.ExtendBaseWidget(b)
	return b
}

func newGhostButton(label, icon string, tapped func()) *pillButton {
	b := &pillButton{iconName: icon, danger: true}
	b.Text, b.OnTapped = label, tapped
	b.ExtendBaseWidget(b)
	return b
}

func (b *pillButton) Cursor() desktop.Cursor         { return desktop.PointerCursor }
func (b *pillButton) MouseIn(*desktop.MouseEvent)    { b.hovered = true; b.Refresh() }
func (b *pillButton) MouseMoved(*desktop.MouseEvent) {}
func (b *pillButton) MouseOut()                      { b.hovered = false; b.Refresh() }
func (b *pillButton) FocusGained()                   { b.focused = true; b.Refresh() }
func (b *pillButton) FocusLost()                     { b.focused = false; b.Refresh() }
func (b *pillButton) TypedKey(event *fyne.KeyEvent) {
	if !b.Disabled() && b.OnTapped != nil && (event.Name == fyne.KeyReturn || event.Name == fyne.KeySpace) {
		b.OnTapped()
	}
}

func (b *pillButton) CreateRenderer() fyne.WidgetRenderer {
	height := float32(40)
	if !b.primary {
		height = 36
	}
	glow := canvas.NewRectangle(color.Transparent)
	glow.CornerRadius = radiusButton
	fill := roundedGradient(func() color.NRGBA { return current.accent }, func() color.NRGBA { return current.accentEnd }, float64(radiusButton)/40)
	ghost := canvas.NewRectangle(current.hover)
	ghost.CornerRadius = 11
	ghost.StrokeWidth = 1
	shine := canvas.NewRectangle(color.Transparent)
	shine.CornerRadius = radiusButton
	ring := canvas.NewRectangle(color.Transparent)
	ring.CornerRadius = radiusButton + 2
	ring.StrokeWidth = 2
	icon := iconImage(b.iconName, current.onAccent, 17)
	label := textLine(b.Text, 14, current.onAccent, true)
	size := canvas.NewRectangle(color.Transparent)
	size.SetMinSize(fyne.NewSize(0, height))
	if b.primary {
		size.SetMinSize(fyne.NewSize(160, height))
	}
	face := container.NewCenter(inset(container.New(layout.NewCustomPaddedHBoxLayout(7), container.NewCenter(icon), container.NewCenter(label)), 0, 12))
	r := &pillButtonRenderer{button: b, glow: glow, fill: fill, ghost: ghost, shine: shine, ring: ring, icon: icon, label: label}
	r.WidgetRenderer = widget.NewSimpleRenderer(container.NewStack(size, glow, fill, ghost, shine, ring, face))
	r.Refresh()
	return r
}

type pillButtonRenderer struct {
	fyne.WidgetRenderer
	button                   *pillButton
	glow, ghost, shine, ring *canvas.Rectangle
	fill                     *canvas.Raster
	icon                     *canvas.Image
	label                    *canvas.Text
}

func (r *pillButtonRenderer) Refresh() {
	b := r.button
	r.label.Text = b.Text
	textColor := current.ink
	iconColor := current.danger
	if b.primary {
		r.fill.Show()
		r.ghost.Hide()
		textColor, iconColor = current.onAccent, current.onAccent
		r.glow.FillColor = current.accent
		r.glow.Shadow = canvas.Shadow{Color: current.buttonShadow, BlurRadius: 20, Offset: fyne.NewPos(0, 8), Variant: canvas.DropShadow}
		r.glow.Show()
	} else {
		r.fill.Hide()
		r.glow.Hide()
		r.ghost.Show()
		r.ghost.FillColor, r.ghost.StrokeColor = current.hover, current.panelStroke
		if b.inverted {
			r.ghost.FillColor, r.ghost.StrokeColor = withAlpha(white, 242), color.Transparent
			textColor, iconColor = color.NRGBA{R: 159, G: 18, B: 57, A: 255}, color.NRGBA{R: 159, G: 18, B: 57, A: 255}
		} else if !b.danger {
			iconColor = current.ink
		}
	}
	r.shine.FillColor = color.Transparent
	if b.hovered && !b.Disabled() {
		r.shine.FillColor = withAlpha(white, 30)
		if !b.primary && !b.inverted {
			r.shine.FillColor = current.hover
		}
	}
	r.ring.StrokeColor = color.Transparent
	if b.focused {
		r.ring.StrokeColor = withAlpha(current.accent, 140)
	}
	r.label.Color = textColor
	r.label.TextSize = 14
	if !b.primary {
		r.label.TextSize = 13
	}
	r.icon.Resource = assets.Icon(b.iconName, iconColor)
	iconSize := float32(16)
	if b.primary {
		iconSize = 17
	}
	r.icon.SetMinSize(fyne.NewSquareSize(iconSize))
	r.glow.Refresh()
	r.ghost.Refresh()
	r.shine.Refresh()
	r.ring.Refresh()
	r.fill.Refresh()
	r.icon.Refresh()
	r.label.Refresh()
	r.WidgetRenderer.Refresh()
}

// toggle is an on/off switch with a gradient track.
type toggle struct {
	widget.BaseWidget
	On        bool
	OnChanged func(bool)
	disabled  bool
	focused   bool
	label     string
}

func newToggle(label string, on bool, changed func(bool)) *toggle {
	t := &toggle{On: on, OnChanged: changed, label: label}
	t.ExtendBaseWidget(t)
	return t
}

func (t *toggle) Disable()               { t.disabled = true; t.Refresh() }
func (t *toggle) Disabled() bool         { return t.disabled }
func (t *toggle) Cursor() desktop.Cursor { return desktop.PointerCursor }
func (t *toggle) FocusGained()           { t.focused = true; t.Refresh() }
func (t *toggle) FocusLost()             { t.focused = false; t.Refresh() }
func (t *toggle) TypedRune(rune)         {}
func (t *toggle) TypedKey(event *fyne.KeyEvent) {
	if event.Name == fyne.KeySpace || event.Name == fyne.KeyReturn {
		t.Tapped(nil)
	}
}
func (t *toggle) AccessibilityLabel() string { return t.label }

func (t *toggle) Tapped(*fyne.PointEvent) {
	if t.disabled {
		return
	}
	t.On = !t.On
	t.Refresh()
	if t.OnChanged != nil {
		t.OnChanged(t.On)
	}
}

func (t *toggle) CreateRenderer() fyne.WidgetRenderer {
	off := canvas.NewRectangle(current.track)
	off.CornerRadius = 10
	on := roundedGradient(func() color.NRGBA { return current.accent }, func() color.NRGBA { return current.accentEnd }, .5)
	knob := canvas.NewCircle(white)
	knob.Resize(fyne.NewSquareSize(16))
	ring := canvas.NewRectangle(color.Transparent)
	ring.CornerRadius = 12
	ring.StrokeWidth = 2
	r := &toggleRenderer{t: t, off: off, on: on, knob: knob, ring: ring}
	r.objects = []fyne.CanvasObject{off, on, ring, knob}
	r.Refresh()
	return r
}

type toggleRenderer struct {
	t       *toggle
	off     *canvas.Rectangle
	on      *canvas.Raster
	knob    *canvas.Circle
	ring    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *toggleRenderer) MinSize() fyne.Size           { return fyne.NewSize(34, 20) }
func (r *toggleRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *toggleRenderer) Destroy()                     {}

func (r *toggleRenderer) Layout(size fyne.Size) {
	track := fyne.NewSize(34, 20)
	pos := fyne.NewPos(size.Width-track.Width, (size.Height-track.Height)/2)
	for _, object := range []fyne.CanvasObject{r.off, r.on} {
		object.Resize(track)
		object.Move(pos)
	}
	r.ring.Resize(track.AddWidthHeight(4, 4))
	r.ring.Move(pos.SubtractXY(2, 2))
	x := pos.X + 2
	if r.t.On {
		x = pos.X + 16
	}
	r.knob.Move(fyne.NewPos(x, pos.Y+2))
}

func (r *toggleRenderer) Refresh() {
	r.off.FillColor = current.track
	if r.t.On {
		r.on.Show()
	} else {
		r.on.Hide()
	}
	r.ring.StrokeColor = color.Transparent
	if r.t.focused {
		r.ring.StrokeColor = withAlpha(current.accent, 140)
	}
	r.knob.FillColor = white
	if r.t.disabled {
		r.knob.FillColor = withAlpha(white, 150)
	}
	r.Layout(r.t.Size())
	canvas.Refresh(r.off)
	canvas.Refresh(r.on)
	canvas.Refresh(r.ring)
	canvas.Refresh(r.knob)
}

// spinner is a rotating arc used while the power action starts.
type spinner struct {
	widget.BaseWidget
	size  float32
	shade color.Color
	arc   *canvas.Arc
	stop  func()
}

func newSpinner(size float32, shade color.Color) *spinner {
	s := &spinner{size: size, shade: shade}
	s.ExtendBaseWidget(s)
	return s
}

func (s *spinner) CreateRenderer() fyne.WidgetRenderer {
	track := canvas.NewArc(0, 360, .78, withAlpha(s.shade, 64))
	s.arc = canvas.NewArc(0, 90, .78, s.shade)
	s.arc.CornerRadius = 2
	bounds := canvas.NewRectangle(color.Transparent)
	bounds.SetMinSize(fyne.NewSquareSize(s.size))
	return widget.NewSimpleRenderer(container.NewStack(bounds, track, s.arc))
}

// start spins until stop. Without animations it stays still.
func (s *spinner) start() {
	s.halt()
	if s.arc == nil {
		return
	}
	s.stop = loop(900*time.Millisecond, func(progress float32) {
		s.arc.StartAngle = 360 * progress
		s.arc.EndAngle = s.arc.StartAngle + 90
		s.arc.Refresh()
	})
}

func (s *spinner) halt() {
	if s.stop != nil {
		s.stop()
		s.stop = nil
	}
}

// slideLayout places two views side by side and slides between them as
// offset goes from 0 (first view) to 1 (second view).
type slideLayout struct{ offset float32 }

func (l *slideLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	size := fyne.NewSize(0, 0)
	for _, object := range objects {
		size = size.Max(object.MinSize())
	}
	return size
}

func (l *slideLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	shift := (size.Width + 24) * l.offset
	for i, object := range objects {
		object.Resize(size)
		object.Move(fyne.NewPos(float32(i)*(size.Width+24)-shift, 0))
		if i == 0 && l.offset >= 1 || i == 1 && l.offset <= 0 {
			object.Hide()
		} else {
			object.Show()
		}
	}
}

// freeLayout leaves children where effects put them.
type freeLayout struct{}

func (freeLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }
func (freeLayout) Layout([]fyne.CanvasObject, fyne.Size) {}

// spreadEffect fills a window with red starting from a point: a growing
// circle that is replaced by a gradient once it covers the window.
type spreadEffect struct {
	layer    *fyne.Container
	circle   *canvas.Circle
	gradient *canvas.LinearGradient
	stop     func()
}

func newSpreadEffect() *spreadEffect {
	e := &spreadEffect{
		circle:   canvas.NewCircle(cancelRed),
		gradient: canvas.NewLinearGradient(cancelRed, cancelDeep, 315),
	}
	e.circle.Hide()
	e.gradient.Hide()
	e.layer = container.New(freeLayout{}, e.gradient, e.circle)
	return e
}

// play spreads from origin across an area of the given size. covered runs
// once the red reaches most of the area, so white text can switch on over
// red rather than over the light background.
func (e *spreadEffect) play(origin fyne.Position, area fyne.Size, covered func()) {
	e.reset()
	radius := float32(math.Hypot(
		float64(max(origin.X, area.Width-origin.X)),
		float64(max(origin.Y, area.Height-origin.Y)),
	))
	e.gradient.Resize(area)
	e.gradient.Move(fyne.NewPos(0, 0))
	e.circle.Show()
	notified := false
	e.stop = animate(600*time.Millisecond, fyne.AnimationEaseOut, func(progress float32) {
		r := radius * progress
		e.circle.Resize(fyne.NewSquareSize(r * 2))
		e.circle.Move(origin.SubtractXY(r, r))
		if progress >= .8 && !notified && covered != nil {
			notified = true
			covered()
		}
		if progress >= 1 {
			e.gradient.Show()
			e.circle.Hide()
		}
	})
}

// fade hides the red over the duration.
func (e *spreadEffect) fade(duration time.Duration, done func()) {
	start, end := cancelRed, cancelDeep
	e.stop = animate(duration, fyne.AnimationEaseInOut, func(progress float32) {
		e.gradient.StartColor = withAlpha(start, uint8(float32(start.A)*(1-progress)))
		e.gradient.EndColor = withAlpha(end, uint8(float32(end.A)*(1-progress)))
		e.gradient.Refresh()
		if progress >= 1 {
			e.reset()
			if done != nil {
				done()
			}
		}
	})
}

func (e *spreadEffect) reset() {
	if e.stop != nil {
		e.stop()
		e.stop = nil
	}
	e.circle.Hide()
	e.gradient.Hide()
	e.gradient.StartColor, e.gradient.EndColor = cancelRed, cancelDeep
}

func (e *spreadEffect) active() bool { return e.gradient.Visible() || e.circle.Visible() }
