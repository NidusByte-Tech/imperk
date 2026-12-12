//go:build !windows && !linux && !darwin

package power

import (
	"fmt"

	"github.com/berksemerci/pc-closer/internal/timer"
)

// ForceCloseSupported is false on platforms without native power actions.
const ForceCloseSupported = false

func commandFor(action timer.Action, _ bool) (nativeCommand, error) {
	return nativeCommand{}, fmt.Errorf("power action %q is unsupported on this platform", action)
}
