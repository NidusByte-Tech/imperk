package bootstrap

import (
	"testing"

	procyonruntime "go.codnect.io/procyon/runtime"

	"github.com/NidusByte-Tech/imperk/internal/autostart"
)

// Procyon parses the command line before the app starts and stops at an
// option it does not accept.
func TestProcyonAcceptsTheBackgroundFlag(t *testing.T) {
	if _, err := procyonruntime.ParseArgs([]string{autostart.BackgroundFlag}); err != nil {
		t.Fatal(err)
	}
}
