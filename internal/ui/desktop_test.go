package ui

import (
	"context"
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/NidusByte-Tech/imperk/internal/timer"
)

func TestActionTilesActivateByPointerAndKeyboard(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	d := &Desktop{startButton: newPrimaryButton("", "timer", nil)}
	cards := d.actionCards()
	restart := cards.Objects[1].(*actionTile)
	test.Tap(restart)
	if d.action != timer.ActionRestart || !restart.selected || d.startButton.Text != "Schedule restart" {
		t.Fatal("click did not select restart")
	}
	sleep := cards.Objects[2].(*actionTile)
	sleep.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if d.action != timer.ActionSleep || restart.selected || !sleep.selected {
		t.Fatal("Enter did not move selection to sleep")
	}
}

func TestFormatDuration(t *testing.T) {
	if got := formatDuration(90*time.Minute + 3*time.Second); got != "01:30:03" {
		t.Fatalf("formatDuration = %q", got)
	}
}

func TestViewsFitShorterWindows(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	d := New(app, nil)
	assertFits := func(name string, window fyne.Window, width, height float32) {
		t.Helper()
		minimum := window.Content().MinSize()
		if minimum.Width > width || minimum.Height > height {
			t.Errorf("%s requires %v, window is %v", name, minimum, fyne.NewSize(width, height))
		}
	}

	assertFits("delay mode", d.window, fullWidth, fullHeight)
	d.showError("Enter a delay greater than zero.")
	assertFits("delay mode with validation error", d.window, fullWidth, fullHeight)
	d.showError("")
	d.mode = timer.ModeClock
	d.durationBox.Hide()
	d.clockBox.Show()
	d.refreshEstimate()
	assertFits("clock-time mode", d.window, fullWidth, fullHeight)

	snapshot := timer.Snapshot{
		Action: timer.ActionShutdown, Phase: timer.PhaseWarning,
		Remaining: 9 * time.Second, Initial: time.Minute, Target: time.Now().Add(9 * time.Second),
	}
	d.buildCompact()
	d.refresh(snapshot)
	assertFits("final warning", d.window, fullWidth, fullHeight)
	assertFits("compact warning", d.compactWindow, compactWidth, compactHeight)

	d.refresh(timer.Snapshot{Phase: timer.PhaseIdle, Error: "Dry-run mode is on (IMPERK_DRY_RUN=1), so the power action was not run."})
	assertFits("compact error", d.compactWindow, compactWidth, compactHeight)
}

func TestTimingControlsKeepSelectionAndGeometry(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	d := New(app, nil)
	content := d.window.Content()
	content.Resize(fyne.NewSize(fullWidth, fullHeight))
	controls := map[string]*scheduleControl{}
	walkContents(content, func(obj fyne.CanvasObject) {
		if item, ok := obj.(*scheduleControl); ok {
			controls[item.accessibleName] = item
		}
		if _, editable := obj.(*widget.Entry); editable {
			t.Error("timing controls must have no editable text entry")
		}
	})
	minus, plus := controls["Decrease minutes"], controls["Increase minutes"]
	delay, clock := controls["After a delay"], controls["At a clock time"]
	if minus == nil || plus == nil || delay == nil || clock == nil {
		t.Fatal("expected delay, clock, and minute controls")
	}

	size := plus.Size()
	if d.minutes.readout.Size().Width > 55 {
		t.Fatalf("minute input is wider than the compact design: %v", d.minutes.readout.Size())
	}
	test.Tap(plus)
	test.Tap(plus)
	minus.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if d.minutes.value != 31 || d.minutes.digits.Text != "31" || plus.Size() != size || plus.emphasis != 0 || plus.animating {
		t.Fatalf("step feedback changed geometry or failed to settle (minutes %d, size %v)", d.minutes.value, plus.Size())
	}
	d.minutes.setValue(59)
	test.Tap(plus)
	if d.minutes.value != 59 {
		t.Fatalf("minutes exceeded their upper bound: %d", d.minutes.value)
	}

	feedbackPosition := app.Driver().AbsolutePositionForObject(d.feedback)
	test.Tap(clock)
	if d.mode != timer.ModeClock || delay.selected || !clock.selected || !d.clockBox.Visible() || d.durationBox.Visible() {
		t.Fatal("clock selection did not match the visible form")
	}
	if clock.emphasis != 1 || delay.emphasis != 0 || clock.AccessibilityLabel() != "At a clock time, selected" {
		t.Fatal("clock selection did not settle or announce its selected state")
	}
	if d.clockIn == nil || d.clockIn.hour.Size().Width > 40 || d.clockIn.minute.Size().Width > 40 {
		t.Fatal("clock input is missing or wider than the compact design")
	}
	if got := app.Driver().AbsolutePositionForObject(d.feedback); got != feedbackPosition {
		t.Fatalf("switching modes moved the feedback from %v to %v", feedbackPosition, got)
	}
	delay.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if d.mode != timer.ModeDuration || !delay.selected || clock.selected || !d.durationBox.Visible() || d.clockBox.Visible() {
		t.Fatal("keyboard activation did not restore the delay form")
	}
}

func abs(value float32) float32 { return max(value, -value) }

func walkContents(obj fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	visit(obj)
	if group, ok := obj.(*fyne.Container); ok {
		for _, child := range group.Objects {
			walkContents(child, visit)
		}
	}
}

func TestTimeFieldsAcceptTyping(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	d := New(app, nil)
	field := d.minutes.field
	d.window.Canvas().Focus(field)
	field.TypedRune('4')
	field.TypedRune('5')
	if d.minutes.value != 45 || d.scheduleRequest().Duration != time.Hour+45*time.Minute {
		t.Fatalf("typed minutes did not reach the schedule: %d", d.minutes.value)
	}
	field.TypedRune('9')
	field.TypedRune('9')
	d.window.Canvas().Unfocus()
	if d.minutes.value != 59 {
		t.Fatalf("typed minutes were not clamped: %d", d.minutes.value)
	}
	d.window.Canvas().Focus(field)
	field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	field.TypedRune('7')
	field.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if d.minutes.value != 7 {
		t.Fatalf("arrow keys and typing did not update the value: %d", d.minutes.value)
	}

	d.mode = timer.ModeClock
	d.window.Canvas().Focus(d.clockIn.hour)
	d.clockIn.hour.TypedRune('0')
	d.clockIn.hour.TypedRune('7')
	d.window.Canvas().Focus(d.clockIn.minute)
	d.clockIn.minute.TypedRune('0')
	d.clockIn.minute.TypedRune('5')
	d.window.Canvas().Unfocus()
	if request := d.scheduleRequest(); request.Hour != 7 || request.Minute != 5 {
		t.Fatalf("typed clock time = %02d:%02d, want 07:05", request.Hour, request.Minute)
	}
}

func TestTwelveHourClockUsesPeriods(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Preferences().SetString(preferenceTimeFormat, timeFormat12)
	defer func() { clock12 = false }()
	d := New(app, nil)
	if !d.uses12Hour() || d.clockIn.hour.value != 11 || d.clockIn.hour.maximum != 12 {
		t.Fatalf("23:30 should show as 11 PM in the 12-hour clock (hour field %d)", d.clockIn.hour.value)
	}
	var am *scheduleControl
	walkContents(d.clockIn.content, func(object fyne.CanvasObject) {
		if control, ok := object.(*scheduleControl); ok && control.Text == "AM" {
			am = control
		}
	})
	if am == nil {
		t.Fatal("the AM/PM choice is missing")
	}
	test.Tap(am)
	if d.clockHour != 11 {
		t.Fatalf("choosing AM gave hour %d, want 11", d.clockHour)
	}
	if got := formatTarget(time.Date(2026, 12, 1, 23, 5, 0, 0, time.Local)); got != "Tue, Dec 1 · 11:05 PM" {
		t.Fatalf("formatTarget = %q", got)
	}
}

type quitTestScheduler struct {
	queued    func()
	cancelled bool
	stopped   bool
}

func (s *quitTestScheduler) Schedule(_ time.Time, task func()) (timer.Cancellation, error) {
	s.queued = task
	return s, nil
}

func (s *quitTestScheduler) Cancel()   { s.cancelled = true }
func (s *quitTestScheduler) Shutdown() { s.stopped = true }

type quitTestClock struct{ now time.Time }

func (c *quitTestClock) Now() time.Time { return c.now }

func TestMinimizeKeepsScheduleAndQuitCancelsIt(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	scheduler := &quitTestScheduler{}
	clock := &quitTestClock{now: time.Now()}
	// A nil power service here makes any accidental execution fail the test.
	engine := timer.NewEngine(clock, scheduler, nil)
	d := New(app, engine)
	if _, err := engine.Start(context.Background(), d.scheduleRequest()); err != nil {
		t.Fatal(err)
	}
	minimize, close := d.windowButtons(d.window)
	test.Tap(minimize)
	if !engine.Snapshot().Active() || scheduler.cancelled {
		t.Fatal("minimize cancelled the timer")
	}
	test.Tap(close)
	clock.now = clock.now.Add(2 * time.Hour)
	scheduler.queued()
	if engine.Snapshot().Active() || !scheduler.cancelled || !scheduler.stopped {
		t.Fatal("quit left timer work pending")
	}
}

func TestCompactWidgetShowsProgressAndActionState(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	d := New(app, nil)
	d.buildCompact()
	d.compactWindow.Content().Resize(fyne.NewSize(compactWidth, compactHeight))
	view := d.widgetView
	fullPosition := app.Driver().AbsolutePositionForObject(view.full)
	target := time.Date(2026, time.November, 30, 23, 30, 0, 0, time.Local)
	d.refresh(timer.Snapshot{Action: timer.ActionShutdown, Phase: timer.PhaseRunning,
		Initial: time.Minute, Remaining: 40 * time.Second, Target: target})
	if view.status.Text != "Shut down" || view.status.Size().Width < view.status.MinSize().Width {
		t.Fatal("the shutdown label does not fit in the widget")
	}
	d.refresh(timer.Snapshot{
		Action: timer.ActionSleep, Phase: timer.PhaseWarning,
		Initial: 40 * time.Second, Remaining: 8 * time.Second, Target: target,
	})
	d.compactWindow.Content().Resize(fyne.NewSize(compactWidth, compactHeight))
	if view.digits.Text != "00:00:08" || view.status.Text != "Soon" || !view.cancel.Visible() ||
		view.meter.fraction != .8 || view.fill.FillColor != color.Color(current.warnText) || view.fill.Size().Width <= 0 ||
		!view.sweep.Visible() || view.sweepAt.progress != 1 || view.sweepFill.FillColor != color.Color(withAlpha(current.ink, 26)) ||
		view.progress.Position().Y >= compactHeight || app.Driver().AbsolutePositionForObject(view.cancel).X <= 0 {
		t.Fatalf("widget warning or controls missing: status=%q progress=%v cancel at %v",
			view.status.Text, view.fill.Size(), app.Driver().AbsolutePositionForObject(view.cancel))
	}

	d.refresh(timer.Snapshot{
		Action: timer.ActionSleep, Phase: timer.PhaseWarning,
		Initial: 40 * time.Second, Remaining: 2 * time.Second, Target: target,
	})
	if view.status.Color != color.Color(current.warnText) || view.sweepFill.FillColor != color.Color(withAlpha(current.ink, 46)) {
		t.Fatal("the last three seconds are not stronger")
	}

	d.refresh(timer.Snapshot{Phase: timer.PhaseIdle})
	if view.sweep.Visible() || view.cancel.Visible() || view.meter.fraction != 0 || view.fill.Size().Width != 0 ||
		view.digits.Text != "00:00:00" || view.status.Text != "Ready" {
		t.Fatal("widget did not reset after returning to idle")
	}
	if !view.full.Visible() || app.Driver().AbsolutePositionForObject(view.full) != fullPosition {
		t.Fatal("full-view control moved or disappeared after cancelling")
	}
}

func TestTitleControlsAlignAndAboutFitsWithoutScroll(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	d := New(app, nil)
	d.window.Content().Resize(fyne.NewSize(fullWidth, fullHeight))
	found := 0
	walkContents(d.window.Content(), func(object fyne.CanvasObject) {
		control, ok := object.(*scheduleControl)
		if !ok {
			return
		}
		switch control.accessibleName {
		case "Widget", "Settings", "About", "Minimize to system tray", "Quit and cancel any scheduled action":
			found++
			if position := app.Driver().AbsolutePositionForObject(control); position.Y != 7 || control.Size().Height != 28 {
				t.Errorf("%s is not aligned with the title controls: position %v, size %v",
					control.accessibleName, position, control.Size())
			}
		}
	})
	if found != 5 {
		t.Fatalf("expected five aligned title controls, found %d", found)
	}

	d.showAbout()
	content := d.aboutWindow.Content()
	content.Resize(fyne.NewSize(aboutWidth, aboutHeight))
	if minimum := content.MinSize(); minimum.Width > aboutWidth || minimum.Height > aboutHeight {
		t.Fatalf("About content does not fit: %v", minimum)
	}
	var closeAbout *scheduleControl
	walkContents(content, func(object fyne.CanvasObject) {
		switch item := object.(type) {
		case *container.Scroll:
			t.Error("About contains a scroll container")
		case *scheduleControl:
			if item.accessibleName == "Close About" {
				closeAbout = item
			}
		}
	})
	if closeAbout == nil || app.Driver().AbsolutePositionForObject(closeAbout).Y > 10 {
		t.Fatal("About close button is missing from the title row")
	}
	test.Tap(closeAbout)
	if d.aboutWindow != nil {
		t.Fatal("About close button did not dismiss its window")
	}
}

type trayTestApp struct {
	fyne.App
	initialized bool
	attached    fyne.Window
}

func (a *trayTestApp) SetSystemTrayMenu(*fyne.Menu) {
	a.initialized = true
}

func (a *trayTestApp) SetSystemTrayWindow(window fyne.Window) {
	if a.initialized {
		a.attached = window
	}
}

func (*trayTestApp) SetSystemTrayIcon(fyne.Resource) {}

func TestTrayMenuIsInitializedBeforeBindingWindow(t *testing.T) {
	app := &trayTestApp{App: test.NewApp()}
	defer app.Quit()
	app.Settings().SetTheme(Theme())
	desktop := New(app, nil)
	if app.attached != desktop.window {
		t.Fatal("desktop window was bound before the tray menu was initialized")
	}
}
