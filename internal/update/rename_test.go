package update

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func putFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRenameLegacyWindowsProgram(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "PC Closer.exe")
	putFile(t, old, "imperk")
	moved, err := renameLegacy("windows", old, "", nil)
	if err != nil || moved != filepath.Join(dir, "Imperk.exe") {
		t.Fatalf("moved to %q, %v", moved, err)
	}
	assertOnly(t, dir, "Imperk.exe")

	// Run again under the new name: nothing to do.
	if moved, err := renameLegacy("windows", filepath.Join(dir, "Imperk.exe"), "", nil); moved != "" || err != nil {
		t.Fatalf("renamed an Imperk copy: %q, %v", moved, err)
	}
}

func TestRenameLegacyKeepsAnExistingImperkCopy(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "PC Closer.exe")
	putFile(t, old, "old")
	putFile(t, filepath.Join(dir, "Imperk.exe"), "other")
	if moved, err := renameLegacy("windows", old, "", nil); moved != "" || err != nil {
		t.Fatalf("moved over an existing copy: %q, %v", moved, err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "Imperk.exe")); string(data) != "other" {
		t.Fatal("the existing Imperk copy was replaced")
	}
}

func TestRenameLegacyMacBundle(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "PC Closer.app", "Contents", "MacOS", "imperk")
	putFile(t, executable, "imperk")
	moved, err := renameLegacy("darwin", executable, "", nil)
	want := filepath.Join(dir, "Imperk.app", "Contents", "MacOS", "imperk")
	if err != nil || moved != want {
		t.Fatalf("moved to %q, %v", moved, err)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("bundle not renamed: %v", err)
	}
	assertOnly(t, dir, "Imperk.app")
}

func TestRenameLegacyLinuxProgramAndMenuEntry(t *testing.T) {
	bin, data := t.TempDir(), t.TempDir()
	old := filepath.Join(bin, "pc-closer")
	putFile(t, old, "imperk")
	oldEntry := filepath.Join(data, "applications", "pc-closer.desktop")
	putFile(t, oldEntry, "[Desktop Entry]\nName=PC Closer\nExec="+old+"\nIcon=pc-closer\n")
	oldIcon := filepath.Join(data, "icons", "hicolor", "512x512", "apps", "pc-closer.png")
	putFile(t, oldIcon, "old icon")

	moved, err := renameLegacy("linux", old, data, []byte("png"))
	if err != nil || moved != filepath.Join(bin, "imperk") {
		t.Fatalf("moved to %q, %v", moved, err)
	}
	assertOnly(t, bin, "imperk")
	entry, err := os.ReadFile(filepath.Join(data, "applications", "imperk.desktop"))
	if err != nil || !strings.Contains(string(entry), "Exec="+moved+"\n") || !strings.Contains(string(entry), "Name=Imperk\n") {
		t.Fatalf("menu entry: %q, %v", entry, err)
	}
	if icon, _ := os.ReadFile(filepath.Join(data, "icons", "hicolor", "256x256", "apps", "imperk.png")); string(icon) != "png" {
		t.Fatal("icon not installed")
	}
	for _, gone := range []string{oldEntry, oldIcon} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s was not removed", gone)
		}
	}
}

func TestRenameLegacyLeavesOtherMenuEntries(t *testing.T) {
	bin, data := t.TempDir(), t.TempDir()
	old := filepath.Join(bin, "pc-closer")
	putFile(t, old, "imperk")
	entry := filepath.Join(data, "applications", "pc-closer.desktop")
	putFile(t, entry, "[Desktop Entry]\nExec=/opt/elsewhere/pc-closer\n")
	if _, err := renameLegacy("linux", old, data, []byte("png")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(entry); err != nil {
		t.Fatal("removed a menu entry for another copy")
	}
	if _, err := os.Stat(filepath.Join(data, "applications", "imperk.desktop")); !os.IsNotExist(err) {
		t.Fatal("wrote an entry for a copy it did not rename")
	}
}

func TestLegacyPathsIgnoreOtherNames(t *testing.T) {
	for goos, executable := range map[string]string{
		"windows": `C:\Apps\Imperk.exe`,
		"darwin":  "/Applications/Imperk.app/Contents/MacOS/imperk",
		"linux":   "/home/me/.local/bin/imperk",
	} {
		if from, _, _ := legacyPaths(goos, executable); from != "" {
			t.Errorf("%s: would rename %s", goos, executable)
		}
	}
}
