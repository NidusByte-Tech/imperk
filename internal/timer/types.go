package timer

import (
	"errors"
	"fmt"
	"time"
)

type Action string

const (
	ActionShutdown Action = "shutdown"
	ActionRestart  Action = "restart"
	ActionSleep    Action = "sleep"
)

func (a Action) Validate() error {
	switch a {
	case ActionShutdown, ActionRestart, ActionSleep:
		return nil
	default:
		return fmt.Errorf("unsupported power action %q", a)
	}
}

type Mode string

const (
	ModeDuration Mode = "duration"
	ModeClock    Mode = "clock"
)

type Phase string

const (
	PhaseIdle     Phase = "idle"
	PhaseRunning  Phase = "running"
	PhaseWarning  Phase = "warning"
	PhaseComplete Phase = "complete"
)

type Request struct {
	Action   Action
	Mode     Mode
	Duration time.Duration
	Hour     int
	Minute   int
	// Repeat runs a clock-time request again on later days.
	Repeat Repeat
}

// TargetAt returns the local deadline for a request started at now.
func (r Request) TargetAt(now time.Time) (time.Time, error) {
	if err := r.Action.Validate(); err != nil {
		return time.Time{}, err
	}
	if err := r.Repeat.Validate(); err != nil {
		return time.Time{}, err
	}
	switch r.Mode {
	case ModeDuration:
		if r.Duration <= 0 {
			return time.Time{}, errors.New("Enter a delay greater than zero.")
		}
		return now.Add(r.Duration), nil
	case ModeClock:
		if r.Hour < 0 || r.Hour > 23 || r.Minute < 0 || r.Minute > 59 {
			return time.Time{}, errors.New("clock time is out of range")
		}
		for day := 0; ; day++ {
			target := time.Date(now.Year(), now.Month(), now.Day()+day, r.Hour, r.Minute, 0, 0, now.Location())
			if target.After(now) && r.Repeat.includes(target.Weekday()) {
				return target, nil
			}
		}
	default:
		return time.Time{}, fmt.Errorf("unsupported timer mode %q", r.Mode)
	}
}

type Snapshot struct {
	Action    Action
	Mode      Mode
	Repeat    Repeat
	Phase     Phase
	StartedAt time.Time
	Target    time.Time
	Initial   time.Duration
	Remaining time.Duration
	Error     string
}

func (s Snapshot) Active() bool {
	return s.Phase == PhaseRunning || s.Phase == PhaseWarning
}
