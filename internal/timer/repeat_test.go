package timer

import (
	"context"
	"errors"
	"testing"
	"time"
)

// friday is a Friday, one hour before the 23:00 schedules used below.
var friday = time.Date(2026, time.December, 4, 22, 0, 0, 0, time.Local)

func at(day, hour, minute int) time.Time {
	return time.Date(2026, time.December, day, hour, minute, 0, 0, time.Local)
}

func startRepeating(t *testing.T, repeat Repeat, powerErr error) (*Engine, *fakeClock, *fakePower) {
	t.Helper()
	clock, power := &fakeClock{now: friday}, &fakePower{err: powerErr}
	engine := NewEngine(clock, &fakeScheduler{}, power)
	snapshot, err := engine.Start(context.Background(), Request{Action: ActionSleep, Mode: ModeClock, Hour: 23, Repeat: repeat})
	if err != nil || !snapshot.Target.Equal(at(4, 23, 0)) || snapshot.Repeat != repeat {
		t.Fatalf("start = %+v, %v", snapshot, err)
	}
	return engine, clock, power
}

func TestRepeatPicksMatchingDays(t *testing.T) {
	for _, test := range []struct {
		repeat Repeat
		now    time.Time
		want   time.Time
	}{
		{RepeatDaily, at(4, 23, 0), at(5, 23, 0)},
		{RepeatWeekdays, at(4, 22, 0), at(4, 23, 0)},
		{RepeatWeekdays, at(4, 23, 0), at(7, 23, 0)},
		{RepeatWeekdays, at(6, 12, 0), at(7, 23, 0)},
	} {
		got, err := Request{Action: ActionSleep, Mode: ModeClock, Hour: 23, Repeat: test.repeat}.TargetAt(test.now)
		if err != nil || !got.Equal(test.want) {
			t.Errorf("%s from %v = %v, %v; want %v", test.repeat, test.now, got, err, test.want)
		}
	}
	if _, err := (Request{Action: ActionSleep, Mode: ModeClock, Repeat: "hourly"}).TargetAt(friday); err == nil {
		t.Error("an unknown repeat was accepted")
	}
}

func TestRepeatWaitsForTheNextDayAfterRunning(t *testing.T) {
	engine, clock, power := startRepeating(t, RepeatDaily, nil)
	clock.now = at(4, 23, 0)
	engine.Reconcile(context.Background())
	if len(power.actions) != 1 || engine.Snapshot().Phase != PhaseComplete {
		t.Fatalf("the action did not run: %v %+v", power.actions, engine.Snapshot())
	}
	clock.now = at(5, 8, 0)
	if snapshot := engine.Finish(context.Background()); !snapshot.Active() || !snapshot.Target.Equal(at(5, 23, 0)) {
		t.Fatalf("next run = %+v", snapshot)
	}
}

func TestMissedRepeatIsSkipped(t *testing.T) {
	engine, clock, power := startRepeating(t, RepeatDaily, nil)
	clock.now = at(5, 7, 0) // the computer slept through 23:00
	engine.Reconcile(context.Background())
	if len(power.actions) != 0 {
		t.Fatal("a missed run started after waking")
	}
	if snapshot := engine.Snapshot(); !snapshot.Active() || !snapshot.Target.Equal(at(5, 23, 0)) {
		t.Fatalf("next run = %+v", snapshot)
	}
}

func TestRepeatSurvivesAFailedAction(t *testing.T) {
	engine, clock, _ := startRepeating(t, RepeatDaily, errors.New("denied"))
	clock.now = at(4, 23, 0)
	engine.Reconcile(context.Background())
	if snapshot := engine.Snapshot(); !snapshot.Active() || snapshot.Error != "denied" || !snapshot.Target.Equal(at(5, 23, 0)) {
		t.Fatalf("after a failure = %+v", snapshot)
	}
}

func TestSkipPassesOverOneRun(t *testing.T) {
	engine, _, _ := startRepeating(t, RepeatWeekdays, nil)
	snapshot, err := engine.Skip(context.Background())
	if err != nil || !snapshot.Target.Equal(at(7, 23, 0)) {
		t.Fatalf("skip = %+v, %v", snapshot, err)
	}
	if _, err := engine.Start(context.Background(), Request{Action: ActionSleep, Mode: ModeDuration, Duration: time.Hour}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Skip(context.Background()); err == nil {
		t.Fatal("a one-time timer was skipped")
	}
}

func TestExtendMovesOnlyThisRun(t *testing.T) {
	engine, clock, power := startRepeating(t, RepeatDaily, nil)
	snapshot, err := engine.Extend(context.Background(), 10*time.Minute)
	if err != nil || !snapshot.Target.Equal(at(4, 23, 10)) || snapshot.Initial != 70*time.Minute {
		t.Fatalf("extend = %+v, %v", snapshot, err)
	}
	clock.now = at(4, 23, 5)
	engine.Reconcile(context.Background())
	if len(power.actions) != 0 {
		t.Fatal("the action ran at the old time")
	}
	clock.now = at(4, 23, 10)
	engine.Reconcile(context.Background())
	if len(power.actions) != 1 {
		t.Fatal("the action did not run at the new time")
	}
	if snapshot := engine.Finish(context.Background()); !snapshot.Target.Equal(at(5, 23, 0)) {
		t.Fatalf("the snooze changed the next run: %v", snapshot.Target)
	}
	engine.Cancel()
	if _, err := engine.Extend(context.Background(), time.Minute); err == nil || engine.Snapshot().Active() {
		t.Fatal("an idle timer was extended")
	}
}

func TestFinishEndsAOneTimeTimer(t *testing.T) {
	clock := &fakeClock{now: friday}
	engine := NewEngine(clock, &fakeScheduler{}, &fakePower{})
	if _, err := engine.Start(context.Background(), Request{Action: ActionSleep, Mode: ModeDuration, Duration: time.Minute}); err != nil {
		t.Fatal(err)
	}
	clock.now = clock.now.Add(time.Minute)
	engine.Reconcile(context.Background())
	if snapshot := engine.Finish(context.Background()); snapshot.Phase != PhaseIdle {
		t.Fatalf("after finishing = %+v", snapshot)
	}
}
