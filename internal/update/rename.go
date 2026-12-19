package update

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// PC Closer's updater replaces the program in place, so a copy updated from
// PC Closer 1.2.0 runs Imperk under the old name: PC Closer.exe, PC
// Closer.app, or pc-closer. Windows Explorer also keeps showing the old
// icon it cached for that path. RenameLegacy gives such a copy its own name
// once, on first launch.

var (
	renamedMu  sync.Mutex
	renamedExe string // the program's path after RenameLegacy, if it moved
)

// currentExecutable is the running program's path, following a rename by
// RenameLegacy: Windows keeps reporting the path the program started from.
func currentExecutable() (string, error) {
	renamedMu.Lock()
	defer renamedMu.Unlock()
	if renamedExe != "" {
		return renamedExe, nil
	}
	return os.Executable()
}

// RenameLegacy renames a copy that still has a PC Closer file name to
// Imperk's and returns the new path, or "" when nothing changed. On Linux it
// also moves the menu entry install.sh created, using icon (a PNG) for it.
func RenameLegacy(icon []byte) (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	moved, err := renameLegacy(runtime.GOOS, executable, dataHome(), icon)
	if moved != "" {
		renamedMu.Lock()
		renamedExe = moved
		renamedMu.Unlock()
	}
	return moved, err
}

func renameLegacy(goos, executable, data string, icon []byte) (string, error) {
	from, to, moved := legacyPaths(goos, executable)
	if from == "" {
		return "", nil
	}
	if _, err := os.Lstat(to); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return "", err // an Imperk copy is already there: leave both alone
	}
	if err := os.Rename(from, to); err != nil {
		return "", err
	}
	if goos == "linux" && data != "" {
		if err := moveDesktopEntry(data, from, to, icon); err != nil {
			return moved, err
		}
	}
	return moved, nil
}

// legacyPaths returns what to rename and the program's new path, or empty
// strings when executable does not have a PC Closer name.
func legacyPaths(goos, executable string) (from, to, moved string) {
	dir, name := filepath.Dir(executable), filepath.Base(executable)
	switch goos {
	case "windows":
		if strings.EqualFold(name, "PC Closer.exe") {
			to = filepath.Join(dir, "Imperk.exe")
			return executable, to, to
		}
	case "darwin":
		// PC Closer.app/Contents/MacOS/<program>
		contents := filepath.Dir(dir)
		bundle := filepath.Dir(contents)
		if filepath.Base(dir) == "MacOS" && filepath.Base(contents) == "Contents" && filepath.Base(bundle) == "PC Closer.app" {
			to = filepath.Join(filepath.Dir(bundle), "Imperk.app")
			return bundle, to, filepath.Join(to, "Contents", "MacOS", name)
		}
	default:
		if name == "pc-closer" {
			to = filepath.Join(dir, "imperk")
			return executable, to, to
		}
	}
	return "", "", ""
}

func dataHome() string {
	if data := os.Getenv("XDG_DATA_HOME"); data != "" {
		return data
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "share")
	}
	return ""
}

// desktopEntry is the menu entry install.sh writes, with Exec filled in.
const desktopEntry = `[Desktop Entry]
Type=Application
Name=Imperk
Comment=Schedule a shutdown, restart, or sleep
Comment[tr]=Kapatma, yeniden başlatma veya uyku zamanlayın
Exec=%s
Icon=imperk
Terminal=false
Categories=Utility;
StartupWMClass=imperk
`

// moveDesktopEntry replaces PC Closer's menu entry and icon with Imperk's,
// but only when that entry starts the program that was just renamed.
func moveDesktopEntry(data, from, to string, icon []byte) error {
	apps := filepath.Join(data, "applications")
	old := filepath.Join(apps, "pc-closer.desktop")
	content, err := os.ReadFile(old)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !startsProgram(content, from) {
		return nil
	}
	if len(icon) > 0 {
		icons := filepath.Join(data, "icons", "hicolor", "256x256", "apps")
		if err := os.MkdirAll(icons, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(icons, "imperk.png"), icon, 0o644); err != nil {
			return err
		}
	}
	entry := strings.Replace(desktopEntry, "%s", to, 1)
	if err := os.WriteFile(filepath.Join(apps, "imperk.desktop"), []byte(entry), 0o644); err != nil {
		return err
	}
	os.Remove(filepath.Join(data, "icons", "hicolor", "512x512", "apps", "pc-closer.png"))
	return os.Remove(old)
}

func startsProgram(entry []byte, program string) bool {
	scanner := bufio.NewScanner(bytes.NewReader(entry))
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); strings.HasPrefix(line, "Exec=") {
			return strings.TrimSpace(strings.TrimPrefix(line, "Exec=")) == program
		}
	}
	return false
}
