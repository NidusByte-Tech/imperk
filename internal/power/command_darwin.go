//go:build darwin

package power

import (
	"fmt"

	"github.com/berksemerci/pc-closer/internal/timer"
)

// ForceCloseSupported is false: macOS lets apps ask to save their work, and
// forcing past that would require administrator rights.
const ForceCloseSupported = false

func commandFor(action timer.Action, _ bool) (nativeCommand, error) {
	const program = "osascript"
	switch action {
	case timer.ActionShutdown:
		return nativeCommand{name: program, args: []string{"-e", `tell application "System Events" to shut down`}}, nil
	case timer.ActionRestart:
		return nativeCommand{name: program, args: []string{"-e", `tell application "System Events" to restart`}}, nil
	case timer.ActionSleep:
		return nativeCommand{name: program, args: []string{"-e", `tell application "System Events" to sleep`}}, nil
	default:
		return nativeCommand{}, fmt.Errorf("unsupported power action %q", action)
	}
}
