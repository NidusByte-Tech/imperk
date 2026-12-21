package ui

import (
	"context"
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/NidusByte-Tech/imperk/internal/timer"
)

type notifyTestApp struct {
	fyne.App
	sent []string
}

func (a *notifyTestApp) SendNotification(n *fyne.Notification) { a.sent = append(a.sent, n.Title) }

type failingPower struct{ err error }

func (p failingPower) Execute(context.Context, timer.Action) error { return p.err }

func newScheduleTest(t *testing.T, power timer.PowerService) (*notifyTestApp, *Desktop, *quitTestClock) {
	t.Helper()
	app := &notifyTestApp{App: test.NewApp()}
	t.Cleanup(app.Quit)
	app.Settings().SetTheme(Theme())
	clock := &quitTestClock{now: time.Date(2026, time.December, 4, 22, 0, 0, 0, time.Local)}
	return app, New(app, timer.NewEngine(clock, &quitTestScheduler{}, power)), clock
}

func (d *Desktop) tick(clock *quitTestClock, step time.Duration) {
	clock.now = clock.now.Add(step)
	d.engine.Reconcile(context.Background())
	d.refresh(d.engine.Snapshot())
}

func startNightly(d *Desktop) {
	d.action, d.mode, d.repeat = timer.ActionSleep, timer.ModeClock, timer.RepeatDaily
	d.clockHour, d.clockMinute = 23, 0
	d.start()
}

func TestPresetsSetTheDelay(t *testing.T) {
	_, d, _ := newScheduleTest(t, nil)
	test.Tap(findControl(d.window.Content(), "30 min"))
	if got := d.scheduleRequest().Duration; got != 30*time.Minute {
		t.Fatalf("delay = %v, want 30 minutes", got)
	}
	test.Tap(findControl(d.window.Content(), "2 h"))
	if got := d.scheduleRequest().Duration; got != 2*time.Hour {
		t.Fatalf("delay = %v, want 2 hours", got)
	}
}

func TestWarningsGoOutOnceAndAgainAfterSnooze(t *testing.T) {
	app, d, clock := newScheduleTest(t, nil)
	test.Tap(findControl(d.window.Content(), "15 min"))
	test.Tap(d.startButton)
	d.tick(clock, 10*time.Minute)
	d.tick(clock, time.Second)
	if len(app.sent) != 1 || app.sent[0] != "Shutdown in 5 minutes" {
		t.Fatalf("after 10 minutes: %v", app.sent)
	}
	test.Tap(d.snoozeButton)
	if got := d.engine.Snapshot().Remaining; got != 15*time.Minute-time.Second {
		t.Fatalf("remaining after snooze = %v", got)
	}
	d.tick(clock, 10*time.Minute)
	d.tick(clock, 4*time.Minute)
	d.tick(clock, 30*time.Second)
	if len(app.sent) != 3 || app.sent[2] != "Shutdown in 1 minute" {
		t.Fatalf("after snoozing: %v", app.sent)
	}
}

func TestShortTimersAndTheSettingSendNoWarning(t *testing.T) {
	app, d, clock := newScheduleTest(t, nil)
	d.hours.setValue(0)
	d.minutes.setValue(1)
	d.start()
	d.tick(clock, 30*time.Second)
	d.stopTimer()
	d.changeSettings(func(s *Settings) { s.WarnBefore = false })
	d.minutes.setValue(20)
	d.start()
	d.tick(clock, 16*time.Minute)
	if len(app.sent) != 0 {
		t.Fatalf("unexpected warnings: %v", app.sent)
	}
}

func TestRepeatingScheduleResumesUntilCancelled(t *testing.T) {
	app, d, _ := newScheduleTest(t, nil)
	startNightly(d)
	if !d.skip.Visible() || d.statusLabel.Text != "Repeats every day." {
		t.Fatalf("the repeat is not shown: %q", d.statusLabel.Text)
	}
	if d.timerActive() {
		t.Fatal("a saved schedule blocks updates")
	}

	clock := &quitTestClock{now: time.Date(2026, time.December, 5, 9, 0, 0, 0, time.Local)}
	reopened := New(app, timer.NewEngine(clock, &quitTestScheduler{}, nil))
	if reopened.resumeSchedule() {
		t.Fatal("a run 14 hours away was reported as soon")
	}
	snapshot := reopened.engine.Snapshot()
	if !snapshot.Active() || snapshot.Action != timer.ActionSleep || !snapshot.Target.Equal(time.Date(2026, time.December, 5, 23, 0, 0, 0, time.Local)) {
		t.Fatalf("resumed = %+v", snapshot)
	}
	test.Tap(reopened.skip)
	if day := reopened.engine.Snapshot().Target.Day(); day != 6 {
		t.Fatalf("skipping moved the run to day %d, want 6", day)
	}
	reopened.cancelTimer()
	if _, saved := savedSchedule(app.Preferences()); saved || reopened.engine.Snapshot().Active() {
		t.Fatal("cancelling kept the schedule")
	}
}

func TestResumeShowsAnImminentRun(t *testing.T) {
	app, d, _ := newScheduleTest(t, nil)
	startNightly(d)
	clock := &quitTestClock{now: time.Date(2026, time.December, 5, 22, 57, 0, 0, time.Local)}
	if !New(app, timer.NewEngine(clock, &quitTestScheduler{}, nil)).resumeSchedule() {
		t.Fatal("a run three minutes away stayed hidden")
	}
}

func TestFailedRepeatNotifiesOnceAndKeepsCounting(t *testing.T) {
	app, d, clock := newScheduleTest(t, failingPower{errors.New("denied")})
	d.changeSettings(func(s *Settings) { s.WarnBefore = false })
	startNightly(d)
	d.tick(clock, time.Hour)
	d.tick(clock, time.Second)
	if len(app.sent) != 1 || !d.engine.Snapshot().Active() || d.errorLabel.Visible() {
		t.Fatalf("notifications %v, state %+v", app.sent, d.engine.Snapshot())
	}
}

func TestStartAtLoginToggle(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	on := false
	d.Connect(func(s *Services) {
		s.StartsAtLogin = func() bool { return on }
		s.SetStartAtLogin = func(enabled bool) error { on = enabled; return nil }
	})
	d.showSettings()
	walkContents(d.settingsWindow.Content(), func(object fyne.CanvasObject) {
		if item, ok := object.(*toggle); ok && item.label == "Start with the computer" {
			test.Tap(item)
		}
	})
	if !on {
		t.Fatal("the toggle did not turn it on")
	}
}

func TestRepeatingViewsFit(t *testing.T) {
	for _, lang := range []string{languageEnglish, languageTurkish} {
		app, d, _ := newScheduleTest(t, nil)
		app.Preferences().SetString(preferenceLanguage, lang)
		d.changeSettings(func(s *Settings) { s.Language = lang })
		d.mode = timer.ModeClock
		d.rebuild()
		fits := func(name string, window fyne.Window, width, height float32) {
			if size := window.Content().MinSize(); size.Width > width || size.Height > height {
				t.Errorf("%s %s needs %v", lang, name, size)
			}
		}
		fits("clock form", d.window, fullWidth, fullHeight)
		d.action, d.repeat = timer.ActionRestart, timer.RepeatWeekdays
		d.start()
		d.buildCompact()
		d.refresh(d.engine.Snapshot())
		fits("countdown", d.window, fullWidth, fullHeight)
		fits("widget", d.compactWindow, compactWidth, compactHeight)
	}
	language = languageEnglish
}
