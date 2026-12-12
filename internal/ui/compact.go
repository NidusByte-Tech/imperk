package ui

import (
	"image/color"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

type compactWidget struct {
	d *Desktop

	status    *canvas.Text
	statusRow *fyne.Container
	left      *windowDragArea
	digits    *canvas.Text
	dot       *canvas.Circle
	cancel    *scheduleControl
	full      *scheduleControl
	minimize  *scheduleControl
	close     *scheduleControl
	progress  *fyne.Container
	fill      *canvas.LinearGradient
	track     *canvas.Rectangle
	meter     *meterLayout

	// Final-seconds sweep: a transparent-to-solid gradient that fills from
	// left to right once per second.
	sweep      *fyne.Container
	sweepFade  *canvas.LinearGradient
	sweepSolid *canvas.LinearGradient
	sweepAt    *sweepLayout
	sweepStop  func()
	lastSecond int

	// Cancel: strike through the time, fold it away, slide the message in.
	strike    *canvas.Rectangle
	strikeAt  *strikeLayout
	collapse  *collapseLayout
	digitsBox *fyne.Container
	spread    *spreadEffect
	busy      bool // the cancel sequence owns the widget
	stops     []func()

	// Done: gray wash with a spinner and the action in progress.
	doneLayer   *fyne.Container
	doneWash    *canvas.LinearGradient
	doneText    *canvas.Text
	doneSpinner *spinner
	doneStops   []func()

	action timer.Action
}

// buildCompact creates the widget window, or rebuilds its content in the
// active language and theme when it already exists.
func (d *Desktop) buildCompact() {
	window := d.compactWindow
	if window == nil {
		window = createWindow(d.app, "")
		window.SetFixedSize(true)
		window.SetPadded(false)
		if native, ok := window.(desktop.Window); ok {
			native.RequestAlwaysOnTop()
		}
		window.Resize(fyne.NewSize(compactWidth, compactHeight))
		window.CenterOnScreen()
		window.SetCloseIntercept(d.quit)
	}
	if d.widgetView != nil {
		d.widgetView.stopAll()
	}
	window.SetTitle(T("PC Closer · Widget"))

	view := &compactWidget{
		d:          d,
		status:     textLine(T("Ready"), sizeWidgetText, current.muted, true),
		digits:     textLine("00:00:00", sizeWidgetClock, current.ink, false),
		dot:        canvas.NewCircle(current.accent),
		cancel:     newStopControl(T("Cancel timer"), nil),
		full:       newIconControl("expand", T("Open full view"), d.toggleCompact),
		fill:       canvas.NewLinearGradient(current.accent, current.accentEnd, 270),
		track:      canvas.NewRectangle(current.track),
		meter:      &meterLayout{},
		sweepAt:    &sweepLayout{},
		strike:     canvas.NewRectangle(withAlpha(white, 220)),
		strikeAt:   &strikeLayout{},
		collapse:   &collapseLayout{factor: 1},
		spread:     newSpreadEffect(),
		lastSecond: -1,
	}
	view.cancel.OnTapped = view.cancelTimer
	view.digits.TextStyle = fyne.TextStyle{Monospace: true}
	view.cancel.Hide()
	view.track.CornerRadius = 2
	view.progress = container.New(view.meter, view.track, view.fill)
	view.minimize, view.close = d.windowButtons(window)

	view.sweepFade = canvas.NewLinearGradient(color.Transparent, color.Transparent, 270)
	view.sweepSolid = canvas.NewLinearGradient(color.Transparent, color.Transparent, 270)
	view.sweep = container.New(view.sweepAt, view.sweepFade, view.sweepSolid)
	view.sweep.Hide()

	view.strike.Hide()
	digitsWithStrike := container.New(view.strikeAt, view.digits, view.strike)
	view.digitsBox = container.New(view.collapse, digitsWithStrike)
	dotBox := container.New(&dotLayout{}, view.dot)

	// Keep the buttons in place whether or not Cancel is visible.
	cancelSpace := canvas.NewRectangle(color.Transparent)
	cancelSpace.SetMinSize(view.cancel.MinSize())
	buttons := container.New(layout.NewCustomPaddedHBoxLayout(2),
		container.NewCenter(container.NewStack(cancelSpace, view.cancel)), view.full, view.minimize, view.close)
	view.left = newWindowDragArea(window, container.New(layout.NewCustomPaddedHBoxLayout(8),
		container.NewCenter(view.digitsBox), container.NewCenter(dotBox)))
	view.statusRow = container.NewHBox(container.NewCenter(view.status))
	// Everything except the buttons moves the widget, the status text and
	// the empty space included.
	row := container.NewBorder(nil, nil, view.left, container.NewCenter(buttons), newWindowDragArea(window, view.statusRow))
	content := container.NewBorder(nil, view.progress, nil, nil, row)

	view.doneWash = canvas.NewLinearGradient(withAlpha(doneGray, 0), withAlpha(doneDeep, 0), 315)
	view.doneSpinner = newSpinner(12, withAlpha(white, 230))
	view.doneText = textLine("", 12.5, white, true)
	view.doneLayer = container.NewStack(view.doneWash, container.NewCenter(container.New(layout.NewCustomPaddedHBoxLayout(8),
		container.NewCenter(view.doneSpinner), container.NewCenter(view.doneText))))
	view.doneLayer.Hide()

	setRoundedWindowContent(window, container.NewStack(background(), view.sweep, view.spread.layer,
		inset(content, 5, 10), view.doneLayer))
	d.compactWindow, d.widgetView = window, view
}

func (c *compactWidget) stopAll() {
	for _, stop := range append(c.stops, c.doneStops...) {
		stop()
	}
	c.stops, c.doneStops = nil, nil
	if c.sweepStop != nil {
		c.sweepStop()
	}
	c.doneSpinner.halt()
	c.spread.reset()
}

func (c *compactWidget) refresh(snapshot timer.Snapshot, digits string, fraction float32) {
	if c.busy {
		return
	}
	if snapshot.Action != "" {
		c.action = snapshot.Action
	}
	if c.digits.Text != digits {
		c.digits.Text = digits
		c.digits.Refresh()
	}
	option := optionFor(snapshot.Action)
	tone := color.NRGBA(withAlpha(option.tone, 255))
	status, statusColor, barStart, barEnd := T("Ready"), current.muted, current.accent, current.accentEnd
	digitsColor := current.ink
	switch snapshot.Phase {
	case timer.PhaseRunning:
		status, statusColor = T(option.title), tone
	case timer.PhaseWarning:
		status = T("Soon")
		statusColor, digitsColor = current.warnText, current.warnText
		barStart, barEnd = warnYellow, warnYellow
		if secondsLeft(snapshot) <= 3 {
			statusColor, digitsColor, barStart, barEnd = current.danger, current.danger, ringRed, current.danger
		}
	case timer.PhaseComplete:
		status, statusColor = T("Started"), current.ink
	}
	active := snapshot.Active() || snapshot.Phase == timer.PhaseComplete
	if snapshot.Error != "" {
		status, statusColor = T("Unavailable"), current.danger
	}
	if active {
		c.cancel.Show()
	} else {
		c.cancel.Hide()
	}
	c.dot.Hidden = !active
	c.dot.FillColor = statusColor
	c.dot.Refresh()
	if c.status.Text != status || c.status.Color != color.Color(statusColor) {
		c.status.Text, c.status.Color = status, statusColor
		c.statusRow.Refresh()
	}
	if c.digits.Color != color.Color(digitsColor) {
		c.digits.Color = digitsColor
		c.digits.Refresh()
	}
	if c.meter.fraction != fraction || c.fill.StartColor != color.Color(barStart) {
		c.meter.fraction = fraction
		c.fill.StartColor, c.fill.EndColor = barStart, barEnd
		c.fill.Refresh()
		c.progress.Refresh()
	}
	c.updateSweep(snapshot)
	if snapshot.Phase == timer.PhaseComplete {
		c.showDone(snapshot.Action)
	} else {
		c.hideDone()
	}
}

// updateSweep restarts the fill each second from 10 to 1: yellow, then red
// for the last three seconds.
func (c *compactWidget) updateSweep(snapshot timer.Snapshot) {
	second := secondsLeft(snapshot)
	if snapshot.Phase != timer.PhaseWarning || second <= 0 || second > 10 {
		c.lastSecond = -1
		if c.sweepStop != nil {
			c.sweepStop()
			c.sweepStop = nil
		}
		c.sweep.Hide()
		return
	}
	if second == c.lastSecond {
		return
	}
	c.lastSecond = second
	tone := warnYellow
	strong, middle := uint8(168), uint8(66)
	if second <= 3 {
		tone, strong, middle = color.NRGBA{R: 244, G: 63, B: 94, A: 255}, 184, 72
	}
	c.sweepFade.StartColor, c.sweepFade.EndColor = withAlpha(tone, 0), withAlpha(tone, middle)
	c.sweepSolid.StartColor, c.sweepSolid.EndColor = withAlpha(tone, middle), withAlpha(tone, strong)
	c.sweep.Show()
	if c.sweepStop != nil {
		c.sweepStop()
	}
	c.sweepStop = animate(920*time.Millisecond, fyne.AnimationLinear, func(progress float32) {
		c.sweepAt.progress = progress
		c.sweep.Refresh()
	})
}

// cancelTimer cancels at once, then plays the widget's cancel sequence.
func (c *compactWidget) cancelTimer() {
	action := c.action
	snapshot := c.d.engine.Cancel()
	if c.busy || action == "" || !animationsEnabled() {
		c.d.refresh(snapshot)
		return
	}
	c.busy = true
	if c.sweepStop != nil {
		c.sweepStop()
		c.sweepStop = nil
	}
	c.sweep.Hide()
	c.hideDone()
	origin := fyne.CurrentApp().Driver().AbsolutePositionForObject(c.cancel).Add(fyne.NewPos(c.cancel.Size().Width/2, c.cancel.Size().Height/2))
	c.spread.play(origin, c.d.compactWindow.Canvas().Size(), func() { c.setLight(true) })

	c.strike.Show()
	c.stops = append(c.stops, animate(220*time.Millisecond, fyne.AnimationEaseOut, func(progress float32) {
		c.strikeAt.progress = progress
		c.digitsBox.Refresh()
	}))
	c.stops = append(c.stops, after(450*time.Millisecond, func() {
		c.dot.Hide()
		c.status.Text = T(actionName(action) + " canceled")
		c.statusRow.Refresh()
		c.stops = append(c.stops, animate(400*time.Millisecond, fyne.AnimationEaseInOut, func(progress float32) {
			c.collapse.factor = 1 - progress
			if progress >= 1 {
				// The message takes the time's place at the left edge.
				c.left.Hide()
			}
			c.digits.Color = withAlpha(white, uint8(140*(1-progress)))
			c.strike.FillColor = withAlpha(white, uint8(220*(1-progress)))
			c.digits.Refresh()
			c.strike.Refresh()
			c.digitsBox.Refresh()
			c.d.compactWindow.Content().Refresh()
		}))
	}))
	c.stops = append(c.stops, after(2600*time.Millisecond, func() {
		c.spread.fade(350*time.Millisecond, func() {
			c.busy = false
			c.collapse.factor, c.strikeAt.progress = 1, 0
			c.left.Show()
			c.strike.Hide()
			c.strike.FillColor = withAlpha(white, 220)
			c.setLight(false)
			c.d.refresh(c.d.engine.Snapshot())
			c.d.compactWindow.Content().Refresh()
		})
	}))
}

// setLight draws the widget in white over the red cancel screen.
func (c *compactWidget) setLight(on bool) {
	for _, control := range []*scheduleControl{c.cancel, c.full, c.minimize, c.close} {
		control.light = on
		control.Refresh()
	}
	if on {
		c.status.Color, c.digits.Color = white, withAlpha(white, 140)
		c.track.FillColor = withAlpha(white, 51)
		c.fill.StartColor, c.fill.EndColor = white, white
	} else {
		c.status.Color, c.digits.Color = current.muted, current.ink
		c.track.FillColor = current.track
		c.fill.StartColor, c.fill.EndColor = current.accent, current.accentEnd
	}
	c.status.Refresh()
	c.digits.Refresh()
	c.track.Refresh()
	c.fill.Refresh()
}

func (c *compactWidget) showDone(action timer.Action) {
	if c.doneLayer.Visible() {
		return
	}
	doing := T(actionName(action) + " (doing)")
	c.doneText.Text = doing + "…"
	c.doneText.Color = withAlpha(white, 0)
	c.doneSpinner.Hide()
	c.doneLayer.Show()
	c.doneStops = append(c.doneStops, animate(700*time.Millisecond, fyne.AnimationEaseOut, func(progress float32) {
		c.doneWash.StartColor = withAlpha(doneGray, uint8(float32(doneGray.A)*progress))
		c.doneWash.EndColor = withAlpha(doneDeep, uint8(float32(doneDeep.A)*progress))
		c.doneWash.Refresh()
		// The message appears once the gray covers the countdown.
		c.doneText.Color = withAlpha(white, uint8(235*revealAfter(progress, .5)))
		c.doneText.Refresh()
		if progress >= .5 {
			c.doneSpinner.Show()
		}
	}))
	c.doneSpinner.start()
	c.doneStops = append(c.doneStops, loop(1200*time.Millisecond, func(progress float32) {
		c.doneText.Text = doing + strings.Repeat(".", min(3, int(progress*4)))
		c.doneText.Refresh()
	}))
}

func (c *compactWidget) hideDone() {
	if !c.doneLayer.Visible() {
		return
	}
	for _, stop := range c.doneStops {
		stop()
	}
	c.doneStops = nil
	c.doneSpinner.halt()
	c.doneLayer.Hide()
}

type meterLayout struct{ fraction float32 }

func (*meterLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(1, 3) }

func (m *meterLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Resize(size)
	objects[1].Resize(fyne.NewSize(size.Width*m.fraction, size.Height))
}

// sweepLayout grows a short transparent-to-color gradient followed by a
// stronger gradient, so the left edge is always clear and the right edge is
// always the darkest.
type sweepLayout struct{ progress float32 }

func (*sweepLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (s *sweepLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	total := size.Width * s.progress
	fade := total * .16
	objects[0].Resize(fyne.NewSize(fade, size.Height))
	objects[0].Move(fyne.NewPos(0, 0))
	objects[1].Resize(fyne.NewSize(total-fade, size.Height))
	objects[1].Move(fyne.NewPos(fade, 0))
}

// strikeLayout draws a line through the text that grows with progress.
type strikeLayout struct{ progress float32 }

func (*strikeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size { return objects[0].MinSize() }

func (s *strikeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Resize(size)
	objects[1].Resize(fyne.NewSize(size.Width*s.progress, 1.5))
	objects[1].Move(fyne.NewPos(0, size.Height/2))
}

// collapseLayout narrows the space its content takes to factor × its width;
// the content fades out at the same time, since Fyne does not clip.
type collapseLayout struct{ factor float32 }

func (c *collapseLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	size := objects[0].MinSize()
	return fyne.NewSize(size.Width*c.factor, size.Height)
}

func (c *collapseLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	full := objects[0].MinSize()
	objects[0].Resize(fyne.NewSize(full.Width, size.Height))
	objects[0].Move(fyne.NewPos(0, 0))
	if c.factor <= 0.02 {
		objects[0].Hide()
	} else {
		objects[0].Show()
	}
}

// dotLayout draws the 7 px status dot.
type dotLayout struct{}

func (*dotLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSquareSize(7) }
func (*dotLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Resize(fyne.NewSquareSize(7))
	objects[0].Move(fyne.NewPos((size.Width-7)/2, (size.Height-7)/2))
}
