package logging

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.codnect.io/logy"
)

func TestNewUsesStableDefaultName(t *testing.T) {
	if got := New("").Name(); got != "imperk" {
		t.Fatalf("default logger name = %q", got)
	}
}

func TestNewPreservesExplicitName(t *testing.T) {
	if got := New("imperk.timer").Name(); got != "imperk.timer" {
		t.Fatalf("logger name = %q", got)
	}
}

func TestConfigureFileWritesToTheFolder(t *testing.T) {
	dir := t.TempDir()
	if err := ConfigureFile(dir); err != nil {
		t.Fatal(err)
	}
	New("imperk.test").Info(context.Background(), "hello {}", "file")
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "hello file") {
		t.Fatalf("log file does not contain the message: %q", data)
	}
	// Close the file before the test removes its folder.
	if err := logy.LoadConfig(logy.DefaultConfig()); err != nil {
		t.Fatal(err)
	}
}
