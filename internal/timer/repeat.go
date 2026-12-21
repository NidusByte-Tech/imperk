package timer

import (
	"fmt"
	"time"
)

// Repeat says on which days a clock-time schedule runs again.
type Repeat string

const (
	RepeatNone     Repeat = ""
	RepeatDaily    Repeat = "daily"
	RepeatWeekdays Repeat = "weekdays"
)

func (r Repeat) Validate() error {
	switch r {
	case RepeatNone, RepeatDaily, RepeatWeekdays:
		return nil
	default:
		return fmt.Errorf("unsupported repeat %q", r)
	}
}

func (r Repeat) includes(day time.Weekday) bool {
	return r != RepeatWeekdays || day != time.Saturday && day != time.Sunday
}
