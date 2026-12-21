//go:build windows

package autostart

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

// isolate uses a key of its own, so tests never touch the real sign-in list.
func isolate(t *testing.T) {
	t.Helper()
	previous := runKey
	runKey = `Software\ImperkAutostartTest`
	t.Cleanup(func() {
		_ = registry.DeleteKey(registry.CURRENT_USER, runKey)
		runKey = previous
	})
}
