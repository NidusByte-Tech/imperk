package ui

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/NidusByte-Tech/imperk/internal/timer"
)

// snoozeStep is how much later one snooze moves the action.
const snoozeStep = 10 * time.Minute

// presets are the one-click delays under the time fields.
var presets = []struct {
	label          string
	hours, minutes int
}{{"15 min", 0, 15}, {"30 min", 0, 30}, {"1 h", 1, 0}, {"2 h", 2, 0}}

func (d *Desktop) presetRow() fyne.CanvasObject {
	row := container.NewGridWithColumns(len(presets))
	for _, preset := range presets {
		row.Add(newChipControl(T(preset.label), T(preset.label), func() {
			d.commitFields()
			d.hours.setValue(preset.hours)
			d.minutes.setValue(preset.minutes)
			d.seconds.setValue(0)
			d.showError("")
		}))
	}
	return row
}

var repeats = []timer.Repeat{timer.RepeatNone, timer.RepeatDaily, timer.RepeatWeekdays}

func (d *Desktop) repeatSelector() fyne.CanvasObject {
	selected := 0
	for i, repeat := range repeats {
		if repeat == d.repeat {
			selected = i
		}
	}
	return segmented([]string{T("Once"), T("Every day"), T("Weekdays")}, selected, func(index int) {
		d.repeat = repeats[index]
		d.refreshEstimate()
	})
}

// repeatNote describes a repeating schedule, or is empty for a one-time timer.
func repeatNote(repeat timer.Repeat) string {
	switch repeat {
	case timer.RepeatDaily:
		return T("Repeats every day.")
	case timer.RepeatWeekdays:
		return T("Repeats Monday to Friday.")
	}
	return ""
}

// A repeating schedule is saved when it starts and forgotten when the user
// cancels it, so it continues the next time Imperk opens.
const (
	preferenceRepeat       = "repeat"
	preferenceRepeatAction = "repeatAction"
	preferenceRepeatHour   = "repeatHour"
	preferenceRepeatMinute = "repeatMinute"
)

func saveSchedule(preferences fyne.Preferences, request timer.Request) {
	preferences.SetString(preferenceRepeat, string(request.Repeat))
	if request.Repeat == timer.RepeatNone {
		return
	}
	preferences.SetString(preferenceRepeatAction, string(request.Action))
	preferences.SetInt(preferenceRepeatHour, request.Hour)
	preferences.SetInt(preferenceRepeatMinute, request.Minute)
}

// savedSchedule returns the saved repeating schedule, if it is still valid.
func savedSchedule(preferences fyne.Preferences) (timer.Request, bool) {
	request := timer.Request{
		Mode:   timer.ModeClock,
		Repeat: timer.Repeat(preferences.String(preferenceRepeat)),
		Action: timer.Action(preferences.String(preferenceRepeatAction)),
		Hour:   preferences.Int(preferenceRepeatHour),
		Minute: preferences.Int(preferenceRepeatMinute),
	}
	if request.Repeat == timer.RepeatNone {
		return timer.Request{}, false
	}
	_, err := request.TargetAt(time.Now())
	return request, err == nil
}

// resumeSchedule continues the saved repeating schedule and reports whether
// its next run is so close that the user should see the countdown.
func (d *Desktop) resumeSchedule() (soon bool) {
	request, ok := savedSchedule(d.app.Preferences())
	if !ok || d.engine == nil {
		return false
	}
	d.action, d.mode, d.repeat = request.Action, request.Mode, request.Repeat
	d.clockHour, d.clockMinute = request.Hour, request.Minute
	d.rebuild()
	snapshot, err := d.engine.Start(context.Background(), request)
	if err != nil {
		d.showError(translateError(err.Error()))
		return true
	}
	d.refresh(snapshot)
	return snapshot.Remaining <= warnings[0]
}

// stopTimer cancels the timer and forgets a repeating schedule.
func (d *Desktop) stopTimer() timer.Snapshot {
	saveSchedule(d.app.Preferences(), timer.Request{})
	return d.engine.Cancel()
}

func (d *Desktop) snooze() {
	if snapshot, err := d.engine.Extend(context.Background(), snoozeStep); err == nil {
		d.refresh(snapshot)
	}
}

func (d *Desktop) skipRun() {
	if snapshot, err := d.engine.Skip(context.Background()); err == nil {
		d.refresh(snapshot)
	}
}

// warnings are the times left at which a notification goes out, longest first.
var warnings = []time.Duration{5 * time.Minute, time.Minute}

// warn sends a notification when the time left passes a warning. A timer
// that starts below a warning does not trigger it.
func (d *Desktop) warn(snapshot timer.Snapshot) {
	previous := d.warned
	d.warned = snapshot
	if !d.settings.WarnBefore || !snapshot.Active() || !previous.Active() || !previous.Target.Equal(snapshot.Target) {
		return
	}
	for i := len(warnings) - 1; i >= 0; i-- {
		if left := warnings[i]; previous.Remaining > left && snapshot.Remaining <= left && snapshot.Remaining > 0 {
			title := Tf("%s in %d minutes", T(actionName(snapshot.Action)+" (noun)"), int(left/time.Minute))
			if left == time.Minute {
				title = Tf("%s in 1 minute", T(actionName(snapshot.Action)+" (noun)"))
			}
			d.app.SendNotification(fyne.NewNotification(title, T("Save your work. Open Imperk to snooze or cancel.")))
			return
		}
	}
}

// reportFailure tells the user that a repeating schedule's last run failed.
// The countdown to the next run is already showing, so it notifies instead.
func (d *Desktop) reportFailure(snapshot timer.Snapshot) {
	if d.failedBefore.Equal(snapshot.StartedAt) {
		return
	}
	d.failedBefore = snapshot.StartedAt
	d.app.SendNotification(fyne.NewNotification(T("The scheduled action did not run"), translateError(snapshot.Error)))
}
