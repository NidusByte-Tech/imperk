package bootstrap

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// AppID names the app to Fyne, which keeps its preferences under it.
const AppID = "com.nidusbyte.imperk"

// legacyAppID is the ID used while the app was called PC Closer.
const legacyAppID = "com.pccloser.timer"

// fyneConfigRoot mirrors where Fyne keeps each app's folder on desktops.
func fyneConfigRoot() (string, error) {
	switch runtime.GOOS {
	case "windows":
		home, err := os.UserHomeDir()
		return filepath.Join(home, "AppData", "Roaming", "fyne"), err
	case "darwin":
		home, err := os.UserHomeDir()
		return filepath.Join(home, "Library", "Preferences", "fyne"), err
	default:
		config, err := os.UserConfigDir()
		return filepath.Join(config, "fyne"), err
	}
}

// migratePreferences copies the settings saved under the legacy ID, once,
// so an update from PC Closer keeps the theme, language, and other choices.
// It does nothing when IMPERK already has settings or there are none to copy.
func migratePreferences(root string) error {
	target := filepath.Join(root, AppID, "preferences.json")
	if _, err := os.Stat(target); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	data, err := os.ReadFile(filepath.Join(root, legacyAppID, "preferences.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o600)
}
