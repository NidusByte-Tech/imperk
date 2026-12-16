package logging

import (
	"os"
	"path/filepath"
	"testing"

	oldlogy "codnect.io/logy"
)

// Procyon logs through the older codnect.io/logy, which upstream creates an
// empty logy.log in the working directory for even with file logging off.
// go.mod replaces it with a patched copy in third_party.
func TestProcyonLoggerCreatesNoStrayFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := oldlogy.LoadConfig(&oldlogy.Config{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(".", oldlogy.DefaultLogFileName)); err == nil {
		t.Fatalf("%s was created in the working directory", oldlogy.DefaultLogFileName)
	}
}
