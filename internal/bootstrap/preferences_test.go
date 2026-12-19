package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigratePreferencesCopiesLegacySettingsOnce(t *testing.T) {
	root := t.TempDir()
	if err := migratePreferences(root); err != nil {
		t.Fatalf("nothing to migrate: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, AppID)); !os.IsNotExist(err) {
		t.Fatal("created a folder with nothing to migrate")
	}

	legacy := filepath.Join(root, legacyAppID, "preferences.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := migratePreferences(root); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, AppID, "preferences.json")
	if data, err := os.ReadFile(target); err != nil || string(data) != `{"theme":"dark"}` {
		t.Fatalf("settings not copied: %q, %v", data, err)
	}

	// Later changes under the new ID are kept.
	if err := os.WriteFile(target, []byte(`{"theme":"light"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := migratePreferences(root); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(target); string(data) != `{"theme":"light"}` {
		t.Fatalf("migration overwrote newer settings: %q", data)
	}
}
