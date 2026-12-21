//go:build windows

package power

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows"
)

var procSetSuspendState = windows.NewLazySystemDLL("powrprof.dll").NewProc("SetSuspendState")

func init() { nativeCalls[suspendCall] = suspend }

// suspend puts the computer to sleep and returns once it wakes up. Starting
// SetSuspendState through rundll32 cannot pass its arguments, so Windows would
// hibernate instead whenever hibernation is turned on.
func suspend() error {
	if err := enableShutdownPrivilege(); err != nil {
		return err
	}
	return setSuspendState(procSetSuspendState.Call)
}

func setSuspendState(call func(...uintptr) (uintptr, uintptr, error)) error {
	const hibernate, force, disableWakeEvents = 0, 0, 0
	if ok, _, err := call(hibernate, force, disableWakeEvents); ok == 0 {
		return fmt.Errorf("SetSuspendState: %w", err)
	}
	return nil
}

// enableShutdownPrivilege turns on the privilege SetSuspendState asks for.
// Accounts hold it, but a process starts with it switched off.
func enableShutdownPrivilege() error {
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token); err != nil {
		return fmt.Errorf("open process token: %w", err)
	}
	defer token.Close()
	name, err := windows.UTF16PtrFromString("SeShutdownPrivilege")
	if err != nil {
		return err
	}
	privileges := windows.Tokenprivileges{PrivilegeCount: 1}
	privileges.Privileges[0].Attributes = windows.SE_PRIVILEGE_ENABLED
	if err := windows.LookupPrivilegeValue(nil, name, &privileges.Privileges[0].Luid); err != nil {
		return fmt.Errorf("look up shutdown privilege: %w", err)
	}
	if err := windows.AdjustTokenPrivileges(token, false, &privileges, 0, nil, nil); err != nil && !errors.Is(err, windows.ERROR_NOT_ALL_ASSIGNED) {
		return fmt.Errorf("enable shutdown privilege: %w", err)
	}
	return nil
}
