//go:build windows

package power

import (
	"testing"

	"golang.org/x/sys/windows"

	"github.com/NidusByte-Tech/imperk/internal/timer"
)

// The real call is never made here: it would put the computer to sleep.
func TestSleepAsksForSuspendNotHibernate(t *testing.T) {
	command, err := commandFor(timer.ActionSleep, true)
	if err != nil {
		t.Fatal(err)
	}
	if nativeCalls[command.name] == nil {
		t.Fatalf("%q has no native call", command.name)
	}
	var got []uintptr
	err = setSuspendState(func(args ...uintptr) (uintptr, uintptr, error) {
		got = args
		return 1, 0, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0] != 0 {
		t.Fatalf("arguments = %v, want hibernate off", got)
	}
}

func TestSuspendFailureIsReported(t *testing.T) {
	err := setSuspendState(func(...uintptr) (uintptr, uintptr, error) { return 0, 0, windows.ERROR_NOT_SUPPORTED })
	if err == nil {
		t.Fatal("a failed call returned no error")
	}
}

func TestSuspendPrerequisitesExist(t *testing.T) {
	if err := procSetSuspendState.Find(); err != nil {
		t.Fatal(err)
	}
	if err := enableShutdownPrivilege(); err != nil {
		t.Fatal(err)
	}
}
