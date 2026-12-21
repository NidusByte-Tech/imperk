package scheduler

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"codnect.io/chrono"
	"github.com/NidusByte-Tech/imperk/internal/timer"
)

// Chrono adapts Codnect Chrono's one-shot scheduler to the timer engine.
// The timer engine remains responsible for rejecting stale callbacks because
// cancellation cannot interrupt a callback that has already started.
type Chrono struct {
	delegate chrono.TaskScheduler
	stopOnce sync.Once
}

var _ timer.Scheduler = (*Chrono)(nil)

func NewChrono() *Chrono {
	return &Chrono{delegate: chrono.NewDefaultTaskScheduler()}
}

func (s *Chrono) Schedule(at time.Time, fn func()) (timer.Cancellation, error) {
	cancellation := &guardedCancellation{}
	delegate, err := s.delegate.Schedule(func(context.Context) {
		cancellation.runAt(at, fn)
	}, chrono.WithTime(at))
	if err != nil {
		return nil, err
	}
	cancellation.delegate = delegate
	return cancellation, nil
}

func (s *Chrono) Shutdown() {
	s.stopOnce.Do(func() {
		<-s.delegate.Shutdown()
	})
}

// guardedCancellation closes Chrono's cancellation race: Chrono may already
// have dequeued a task when Cancel is called, so the adapter also rejects the
// callback before it crosses into the timer engine.
type guardedCancellation struct {
	delegate  chrono.ScheduledTask
	cancelled atomic.Bool
	mu        sync.Mutex
	precision *time.Timer
}

func (c *guardedCancellation) Cancel() {
	c.cancelled.Store(true)
	c.mu.Lock()
	if c.precision != nil {
		c.precision.Stop()
	}
	c.mu.Unlock()
	c.delegate.Cancel()
}

func (c *guardedCancellation) runAt(at time.Time, fn func()) {
	if c.cancelled.Load() {
		return
	}
	remaining := time.Until(at)
	if remaining <= 0 {
		if !c.cancelled.Load() {
			fn()
		}
		return
	}

	precision := time.AfterFunc(remaining, func() {
		if !c.cancelled.Load() {
			fn()
		}
	})
	c.mu.Lock()
	if c.cancelled.Load() {
		precision.Stop()
	} else {
		c.precision = precision
	}
	c.mu.Unlock()
}
