package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func zipArchive(t *testing.T, files map[string]string) []byte {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, body := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		entry.Write([]byte(body))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func tarArchive(t *testing.T, files map[string]string) []byte {
	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	writer := tar.NewWriter(compressed)
	for name, body := range files {
		header := &tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}
		if strings.HasSuffix(name, "/") {
			header = &tar.Header{Name: name, Mode: 0o755, Typeflag: tar.TypeDir}
		}
		if err := writer.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		writer.Write([]byte(body))
	}
	writer.Close()
	compressed.Close()
	return buffer.Bytes()
}

// releaseServer publishes one archive and its SHA256SUMS.txt for v2.0.0.
func releaseServer(t *testing.T, asset string, archive []byte, sum string) *httptest.Server {
	if sum == "" {
		digest := sha256.Sum256(archive)
		sum = hex.EncodeToString(digest[:])
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2.0.0/SHA256SUMS.txt":
			fmt.Fprintf(w, "%s  %s\n%s  other.zip\n", sum, asset, strings.Repeat("0", 64))
		case "/v2.0.0/" + asset:
			w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestInstallReplacesTheWindowsProgram(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "PC Closer.exe")
	os.WriteFile(executable, []byte("old"), 0o755)
	asset := AssetName("2.0.0", "windows", "amd64")
	archive := zipArchive(t, map[string]string{
		`PC-Closer-v2.0.0-windows-x64\PC Closer.exe`: "new", // written by an older PowerShell
		"PC-Closer-v2.0.0-windows-x64/README.txt":    "readme",
	})
	server := releaseServer(t, asset, archive, "")
	installer := &Installer{Client: server.Client(), Base: server.URL, Executable: executable, GOOS: "windows", GOARCH: "amd64"}
	if _, err := installer.Install(context.Background(), "v2.0.0"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(executable); string(got) != "new" {
		t.Fatalf("program = %q", got)
	}
	if got, _ := os.ReadFile(executable + ".old"); string(got) != "old" {
		t.Fatalf("the replaced program was not kept until the next start: %q", got)
	}
	installer.CleanUp()
	assertOnly(t, dir, "PC Closer.exe")
}

func TestInstallReplacesTheLinuxProgram(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "pc-closer")
	os.WriteFile(executable, []byte("old"), 0o755)
	asset := AssetName("2.0.0", "linux", "amd64")
	archive := tarArchive(t, map[string]string{
		"PC-Closer-v2.0.0-linux-x64/":           "",
		"PC-Closer-v2.0.0-linux-x64/pc-closer":  "new",
		"PC-Closer-v2.0.0-linux-x64/install.sh": "#!/bin/sh",
	})
	server := releaseServer(t, asset, archive, "")
	installer := &Installer{Client: server.Client(), Base: server.URL, Executable: executable, GOOS: "linux", GOARCH: "amd64"}
	if _, err := installer.Install(context.Background(), "2.0.0"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(executable); string(got) != "new" {
		t.Fatalf("program = %q", got)
	}
	installer.CleanUp()
	assertOnly(t, dir, "pc-closer")
}

func TestInstallReplacesTheMacBundle(t *testing.T) {
	dir := t.TempDir()
	bundle := filepath.Join(dir, "PC Closer.app")
	executable := filepath.Join(bundle, "Contents", "MacOS", "pc-closer")
	os.MkdirAll(filepath.Dir(executable), 0o755)
	os.WriteFile(executable, []byte("old"), 0o755)
	os.WriteFile(filepath.Join(bundle, "Contents", "stale.txt"), []byte("gone"), 0o644)
	asset := AssetName("2.0.0", "darwin", "arm64")
	pkg := "PC-Closer-v2.0.0-macos-apple-silicon/"
	archive := tarArchive(t, map[string]string{
		pkg:                             "",
		pkg + "PC Closer.app/":          "",
		pkg + "PC Closer.app/Contents/": "",
		pkg + "PC Closer.app/Contents/Info.plist":      "plist",
		pkg + "PC Closer.app/Contents/MacOS/pc-closer": "new",
		pkg + "README.txt":                             "readme",
	})
	server := releaseServer(t, asset, archive, "")
	installer := &Installer{Client: server.Client(), Base: server.URL, Executable: executable, GOOS: "darwin", GOARCH: "arm64"}
	if _, err := installer.Install(context.Background(), "2.0.0"); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(executable); string(got) != "new" {
		t.Fatalf("program = %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(bundle, "Contents", "Info.plist")); string(got) != "plist" {
		t.Fatalf("Info.plist = %q", got)
	}
	if _, err := os.Stat(filepath.Join(bundle, "Contents", "stale.txt")); err == nil {
		t.Fatal("the old bundle's files were kept")
	}
	installer.CleanUp()
	assertOnly(t, dir, "PC Closer.app")
}

func TestInstallRejectsAMismatchedDownload(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "PC Closer.exe")
	os.WriteFile(executable, []byte("old"), 0o755)
	asset := AssetName("2.0.0", "windows", "amd64")
	archive := zipArchive(t, map[string]string{"PC-Closer-v2.0.0-windows-x64/PC Closer.exe": "tampered"})
	server := releaseServer(t, asset, archive, strings.Repeat("ab", 32))
	installer := &Installer{Client: server.Client(), Base: server.URL, Executable: executable, GOOS: "windows", GOARCH: "amd64"}
	if _, err := installer.Install(context.Background(), "2.0.0"); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("err = %v", err)
	}
	if got, _ := os.ReadFile(executable); string(got) != "old" {
		t.Fatalf("program = %q", got)
	}
	assertOnly(t, dir, "PC Closer.exe")
}

func TestInstallRejectsUnsafePaths(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "pc-closer")
	os.WriteFile(executable, []byte("old"), 0o755)
	asset := AssetName("2.0.0", "darwin", "amd64")
	bundle := filepath.Join(dir, "PC Closer.app")
	executable = filepath.Join(bundle, "Contents", "MacOS", "pc-closer")
	os.MkdirAll(filepath.Dir(executable), 0o755)
	os.WriteFile(executable, []byte("old"), 0o755)
	archive := tarArchive(t, map[string]string{
		"PC-Closer-v2.0.0-macos-intel/PC Closer.app/../../escape": "bad",
	})
	server := releaseServer(t, asset, archive, "")
	installer := &Installer{Client: server.Client(), Base: server.URL, Executable: executable, GOOS: "darwin", GOARCH: "amd64"}
	if _, err := installer.Install(context.Background(), "2.0.0"); err == nil {
		t.Fatal("expected an error")
	}
	if got, _ := os.ReadFile(executable); string(got) != "old" {
		t.Fatalf("program = %q", got)
	}
}

func TestInstallNeedsAReleasePackage(t *testing.T) {
	installer := &Installer{Executable: filepath.Join(t.TempDir(), "pc-closer"), GOOS: "darwin", GOARCH: "arm64"}
	if _, err := installer.Install(context.Background(), "2.0.0"); err != ErrUnsupported {
		t.Fatalf("a program outside an app bundle: err = %v", err)
	}
	installer = &Installer{GOOS: "freebsd", GOARCH: "amd64"}
	if _, err := installer.Install(context.Background(), "2.0.0"); err != ErrUnsupported {
		t.Fatalf("an unsupported system: err = %v", err)
	}
}

func assertOnly(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	if strings.Join(got, "|") != strings.Join(names, "|") {
		t.Fatalf("folder holds %v, want %v", got, names)
	}
}
