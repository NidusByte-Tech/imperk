package timer

import (
	"context"
	"errors"
	"sync"
	"time"
)

const warningWindow = 10 * time.Second

// missedGrace is how late a repeating schedule may still run. Past it, for
// example when the computer slept through the time, the run is skipped so the
// computer does not turn off right after it wakes.
const missedGrace = 2 * time.Minute

var errStale = errors.New("the timer has changed")

type Clock interface {
	Now() time.Time
}

type Scheduler interface {
	Schedule(time.Time, func()) (Cancellation, error)
	Shutdown()
}

type Cancellation interface {
	Cancel()
}

type PowerService interface {
	Execute(context.Context, Action) error
}

type Engine struct {
	mu         sync.Mutex
	clock      Clock
	scheduler  Scheduler
	power      PowerService
	cancel     Cancellation
	generation uint64
	state      Snapshot
	request    Request
	closed     bool
}

func NewEngine(clock Clock, scheduler Scheduler, power PowerService) *Engine {
	return &Engine{
		clock:     clock,
		scheduler: scheduler,
		power:     power,
		state:     Snapshot{Phase: PhaseIdle},
	}
}

func (e *Engine) Start(ctx context.Context, request Request) (Snapshot, error) {
	return e.arm(ctx, func(now time.Time) (Snapshot, error) {
		state, err := newState(request, now, now)
		if err == nil {
			e.request = request
		}
		return state, err
	})
}

// Extend moves the running timer's deadline later. The next run of a
// repeating schedule keeps its usual time.
func (e *Engine) Extend(ctx context.Context, by time.Duration) (Snapshot, error) {
	return e.arm(ctx, func(now time.Time) (Snapshot, error) {
		if !e.state.Active() || by <= 0 {
			return Snapshot{}, errStale
		}
		state := e.state
		state.Target = state.Target.Add(by)
		state.Initial += by
		return state, nil
	})
}

// Skip passes over the next run of a repeating schedule.
func (e *Engine) Skip(ctx context.Context) (Snapshot, error) {
	return e.arm(ctx, func(now time.Time) (Snapshot, error) {
		if !e.state.Active() || e.state.Repeat == RepeatNone {
			return Snapshot{}, errStale
		}
		after := now
		if e.state.Target.After(after) {
			after = e.state.Target
		}
		return newState(e.request, now, after)
	})
}

// Finish leaves the completed state when the action did not end the session,
// for example after waking from sleep. A repeating schedule waits for its next
// run; any other timer ends.
func (e *Engine) Finish(ctx context.Context) Snapshot {
	e.mu.Lock()
	repeats := e.state.Phase == PhaseComplete && e.state.Repeat != RepeatNone
	generation := e.generation
	e.mu.Unlock()
	if !repeats {
		return e.Cancel()
	}
	e.rearm(ctx, generation, "")
	return e.Snapshot()
}

// rearm schedules a repeating request's next run, unless the timer changed
// since generation was read. message is the error of the run before, if any.
func (e *Engine) rearm(ctx context.Context, generation uint64, message string) {
	_, _ = e.arm(ctx, func(now time.Time) (Snapshot, error) {
		if e.generation != generation {
			return Snapshot{}, errStale
		}
		state, err := newState(e.request, now, now)
		state.Error = message
		return state, err
	})
}

// newState describes a timer started at now for the request's first deadline
// later than after.
func newState(request Request, now, after time.Time) (Snapshot, error) {
	target, err := request.TargetAt(after)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		Action:    request.Action,
		Mode:      request.Mode,
		Repeat:    request.Repeat,
		StartedAt: now,
		Target:    target,
		Initial:   target.Sub(now),
	}, nil
}

// arm replaces the current timer with the one next returns. next runs with
// the lock held; when it fails, the current timer stays as it is.
func (e *Engine) arm(ctx context.Context, next func(now time.Time) (Snapshot, error)) (Snapshot, error) {
	now := e.clock.Now().Round(0)
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return Snapshot{}, errors.New("timer engine is closed")
	}
	state, err := next(now)
	if err != nil {
		e.mu.Unlock()
		return Snapshot{}, err
	}
	e.generation++
	generation := e.generation
	previous := e.cancel
	e.cancel = nil
	state.Remaining = state.Target.Sub(now)
	state.Phase = phaseFor(state.Remaining)
	e.state = state
	e.mu.Unlock()

	if previous != nil {
		previous.Cancel()
	}

	cancellation, err := e.scheduler.Schedule(state.Target, func() {
		e.fire(ctx, generation)
	})
	if err != nil {
		e.mu.Lock()
		if e.generation == generation && e.state.Active() {
			e.state = Snapshot{Phase: PhaseIdle, Error: err.Error()}
		}
		snapshot := e.state
		e.mu.Unlock()
		return snapshot, err
	}

	e.mu.Lock()
	if e.generation != generation || !e.state.Active() {
		e.mu.Unlock()
		cancellation.Cancel()
		return e.Snapshot(), nil
	}
	e.cancel = cancellation
	snapshot := e.snapshotLocked(e.clock.Now())
	e.mu.Unlock()
	return snapshot, nil
}

func (e *Engine) Cancel() Snapshot {
	e.mu.Lock()
	e.generation++
	cancellation := e.cancel
	e.cancel = nil
	e.state = Snapshot{Phase: PhaseIdle}
	snapshot := e.state
	e.mu.Unlock()
	if cancellation != nil {
		cancellation.Cancel()
	}
	return snapshot
}

func (e *Engine) Snapshot() Snapshot {
	e.mu.Lock()
	snapshot := e.snapshotLocked(e.clock.Now())
	e.mu.Unlock()
	return snapshot
}

// Reconcile checks the wall deadline after a clock adjustment or resume,
// even if the scheduler is still waiting on its original delay.
func (e *Engine) Reconcile(ctx context.Context) {
	e.mu.Lock()
	generation := e.generation
	e.mu.Unlock()
	e.fire(ctx, generation)
}

func (e *Engine) Close() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.closed = true
	e.generation++
	cancellation := e.cancel
	e.cancel = nil
	e.state = Snapshot{Phase: PhaseIdle}
	e.mu.Unlock()
	if cancellation != nil {
		cancellation.Cancel()
	}
	e.scheduler.Shutdown()
}

func (e *Engine) snapshotLocked(now time.Time) Snapshot {
	if !e.state.Active() {
		return e.state
	}
	remaining := e.state.Target.Sub(now.Round(0))
	if remaining < 0 {
		remaining = 0
	}
	e.state.Remaining = remaining
	e.state.Phase = phaseFor(remaining)
	return e.state
}

func (e *Engine) fire(ctx context.Context, generation uint64) {
	e.mu.Lock()
	if e.closed || e.generation != generation || !e.state.Active() || e.clock.Now().Before(e.state.Target) {
		e.mu.Unlock()
		return
	}
	if e.state.Repeat != RepeatNone && e.clock.Now().Sub(e.state.Target) > missedGrace {
		e.mu.Unlock()
		e.rearm(ctx, generation, "")
		return
	}
	action := e.state.Action
	repeats := e.state.Repeat != RepeatNone
	cancellation := e.cancel
	e.cancel = nil
	e.state.Remaining = 0
	e.state.Phase = PhaseComplete
	e.mu.Unlock()
	if cancellation != nil {
		cancellation.Cancel()
	}

	err := e.power.Execute(ctx, action)
	if err == nil {
		return
	}
	if repeats {
		e.rearm(ctx, generation, err.Error())
		return
	}

	e.mu.Lock()
	if e.generation == generation && e.state.Phase == PhaseComplete {
		e.state = Snapshot{Phase: PhaseIdle, Error: err.Error()}
	}
	e.mu.Unlock()
}

func phaseFor(remaining time.Duration) Phase {
	if remaining <= warningWindow {
		return PhaseWarning
	}
	return PhaseRunning
}

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }
