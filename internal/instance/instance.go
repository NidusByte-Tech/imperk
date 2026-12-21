// Package instance keeps a single copy of Imperk running per user, so two
// timers cannot act on the computer at once.
package instance

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrRunning means another copy holds the lock.
var ErrRunning = errors.New("Imperk is already running")

// Lock marks the running copy. The system releases it when the process ends,
// even after a crash.
type Lock struct {
	dir, name string
	file      *os.File
}

// Acquire takes the named lock in dir, or returns ErrRunning.
func Acquire(dir, name string) (*Lock, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	l := &Lock{dir: dir, name: name}
	if err := l.Reacquire(); err != nil {
		return nil, err
	}
	l.ShowRequested() // drop a request nobody answered
	return l, nil
}

// Reacquire takes the lock back after Release.
func (l *Lock) Reacquire() error {
	if l.file != nil {
		return nil
	}
	file, err := os.OpenFile(filepath.Join(l.dir, l.name+".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err := lockFile(file); err != nil {
		file.Close()
		return err
	}
	l.file = file
	return nil
}

// Release lets another copy start, for example the one an update installed.
func (l *Lock) Release() {
	if l.file != nil {
		l.file.Close()
		l.file = nil
	}
}

func showFile(dir, name string) string { return filepath.Join(dir, name+".show") }

// RequestShow asks the running copy to show its window.
func RequestShow(dir, name string) error {
	return os.WriteFile(showFile(dir, name), nil, 0o600)
}

// ShowRequested reports, once per request, that another copy was opened.
func (l *Lock) ShowRequested() bool {
	return os.Remove(showFile(l.dir, l.name)) == nil
}
