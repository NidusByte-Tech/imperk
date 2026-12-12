//go:build windows

package power

import (
	"fmt"

	"github.com/berksemerci/pc-closer/internal/timer"
)

// ForceCloseSupported reports whether force can close apps that block a
// shutdown or restart on this platform.
const ForceCloseSupported = true

func commandFor(action timer.Action, force bool) (nativeCommand, error) {
	switch action {
	case timer.ActionShutdown:
		return shutdownCommand("/s", force), nil
	case timer.ActionRestart:
		return shutdownCommand("/r", force), nil
	case timer.ActionSleep:
		return nativeCommand{name: "rundll32.exe", args: []string{"powrprof.dll,SetSuspendState", "0,1,0"}}, nil
	default:
		return nativeCommand{}, fmt.Errorf("unsupported power action %q", action)
	}
}

// shutdownCommand uses /f to close running apps without warning them.
func shutdownCommand(mode string, force bool) nativeCommand {
	args := []string{mode}
	if force {
		args = append(args, "/f")
	}
	return nativeCommand{name: "shutdown.exe", args: append(args, "/t", "0")}
}
