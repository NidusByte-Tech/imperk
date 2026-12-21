//go:build !windows && !darwin

package autostart

import (
	"os"
	"path/filepath"
	"strings"
)

func entryPath() (string, error) {
	config, err := os.UserConfigDir()
	return filepath.Join(config, "autostart", "imperk.desktop"), err
}

// entry quotes the program as the desktop entry specification asks: once for
// the Exec argument and once for the key file's string.
func entry(program string) string {
	quoted := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(program)
	return `[Desktop Entry]
Type=Application
Name=Imperk
Exec="` + quoted + `" ` + BackgroundFlag + `
Icon=imperk
Terminal=false
`
}
