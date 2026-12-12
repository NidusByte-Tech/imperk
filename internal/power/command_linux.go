//go:build linux

package power

import (
	"fmt"

	"github.com/berksemerci/pc-closer/internal/timer"
)

// ForceCloseSupported reports whether force can close apps that block a
// shutdown or restart on this platform.
const ForceCloseSupported = true

func commandFor(action timer.Action, force bool) (nativeCommand, error) {
	var verb string
	switch action {
	case timer.ActionShutdown:
		verb = "poweroff"
	case timer.ActionRestart:
		verb = "reboot"
	case timer.ActionSleep:
		return nativeCommand{name: "systemctl", args: []string{"suspend"}}, nil
	default:
		return nativeCommand{}, fmt.Errorf("unsupported power action %q", action)
	}
	args := []string{verb}
	if force {
		// Ignore inhibitor locks held by apps that would delay or block it.
		args = append(args, "-i")
	}
	return nativeCommand{name: "systemctl", args: args}, nil
}
