// Package autostart opens Imperk when the user signs in. It only writes to
// the user's own settings, so it needs no administrator rights.
package autostart

import (
	"os"
	"path/filepath"
)

// BackgroundFlag tells Imperk to start in the system tray. Procyon rejects
// options without a value and would not start.
const BackgroundFlag = "--background=true"

// Set turns opening at sign-in on or off for the running program.
func Set(enabled bool) error {
	if !enabled {
		return remove()
	}
	program, err := executable()
	if err != nil {
		return err
	}
	return register(program)
}

// Enabled reports whether Imperk opens at sign-in.
func Enabled() bool { return registered() }

// Refresh points an existing entry at the running program, in case it moved.
func Refresh() error {
	if !registered() {
		return nil
	}
	return Set(true)
}

func executable() (string, error) {
	program, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(program); err == nil {
		program = resolved
	}
	return program, nil
}
