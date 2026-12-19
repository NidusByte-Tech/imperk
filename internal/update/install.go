package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ErrUnsupported means this copy of the app cannot replace itself, for
// example when it does not run from a release package.
var ErrUnsupported = errors.New("this copy of Imperk cannot update itself")

const (
	maxArchiveBytes = 512 << 20
	maxSumsBytes    = 64 << 10
	checksumsFile   = "SHA256SUMS.txt"
	oldSuffix       = ".old"
	newSuffix       = ".new"
)

// Installer downloads a release, checks it against the published SHA-256
// sums, and puts it in place of the running app.
type Installer struct {
	Client *http.Client
	// Base is the address of the release folders, DownloadBase by default.
	Base string
	// Executable is the running program; empty means os.Executable.
	Executable string
	// GOOS and GOARCH pick the package; empty means this computer's.
	GOOS, GOARCH string
}

func NewInstaller() *Installer {
	return &Installer{Client: &http.Client{Timeout: 10 * time.Minute}, Base: DownloadBase}
}

// AssetName is the release package for a platform, or "" when there is none.
func AssetName(version, goos, goarch string) string {
	platform := map[string]string{
		"windows/amd64": "windows-x64.zip",
		"linux/amd64":   "linux-x64.tar.gz",
		"darwin/amd64":  "macos-intel.tar.gz",
		"darwin/arm64":  "macos-apple-silicon.tar.gz",
	}[goos+"/"+goarch]
	if platform == "" {
		return ""
	}
	return fmt.Sprintf("Imperk-v%s-%s", strings.TrimPrefix(version, "v"), platform)
}

// Install downloads version and replaces the installed app with it. The
// returned function starts the new version; the caller then quits.
func (i *Installer) Install(ctx context.Context, version string) (restart func() error, err error) {
	version = strings.TrimPrefix(version, "v")
	if _, ok := parse(version); !ok {
		return nil, fmt.Errorf("invalid version %q", version)
	}
	goos, goarch := i.platform()
	asset := AssetName(version, goos, goarch)
	if asset == "" {
		return nil, ErrUnsupported
	}
	target, err := i.target(goos)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(target)
	if err := checkWritable(dir); err != nil {
		return nil, fmt.Errorf("cannot write to %s: %w", dir, err)
	}

	folder := strings.TrimSuffix(i.base(), "/") + "/v" + version + "/"
	want, err := i.checksum(ctx, folder+checksumsFile, asset)
	if err != nil {
		return nil, err
	}
	archive, err := i.download(ctx, folder+asset, dir, want)
	if err != nil {
		return nil, err
	}
	defer os.Remove(archive)

	pkg := strings.TrimSuffix(strings.TrimSuffix(asset, ".zip"), ".tar.gz")
	staged := target + newSuffix
	os.RemoveAll(staged)
	switch goos {
	case "windows":
		err = extractZipFile(archive, pkg+"/Imperk.exe", staged)
	case "linux":
		err = extractTar(archive, pkg+"/imperk", staged)
	default: // darwin: the whole bundle
		err = extractTar(archive, pkg+"/Imperk.app", staged)
	}
	if err != nil {
		os.RemoveAll(staged)
		return nil, err
	}
	if err := swap(target, staged); err != nil {
		os.RemoveAll(staged)
		return nil, err
	}
	return func() error { return launch(goos, target) }, nil
}

// CleanUp removes what an earlier update left behind next to the app. The
// replaced program may still be closing, so a failure is not an error.
func (i *Installer) CleanUp() {
	goos, _ := i.platform()
	if target, err := i.target(goos); err == nil {
		os.RemoveAll(target + oldSuffix)
		os.RemoveAll(target + newSuffix)
	}
}

func (i *Installer) platform() (string, string) {
	goos, goarch := i.GOOS, i.GOARCH
	if goos == "" {
		goos = runtime.GOOS
	}
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	return goos, goarch
}

func (i *Installer) base() string {
	if i.Base != "" {
		return i.Base
	}
	return DownloadBase
}

func (i *Installer) client() *http.Client {
	if i.Client != nil {
		return i.Client
	}
	return http.DefaultClient
}

// target is what gets replaced: the program, or on macOS the app bundle.
func (i *Installer) target(goos string) (string, error) {
	executable := i.Executable
	if executable == "" {
		var err error
		if executable, err = currentExecutable(); err != nil {
			return "", ErrUnsupported
		}
	}
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	if goos != "darwin" {
		return executable, nil
	}
	// Imperk.app/Contents/MacOS/imperk. A copy updated from PC Closer keeps
	// its old file names; only what is inside them changes.
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(executable)))
	if !strings.EqualFold(filepath.Ext(bundle), ".app") ||
		filepath.Base(filepath.Dir(filepath.Dir(executable))) != "Contents" {
		return "", ErrUnsupported
	}
	return bundle, nil
}

func checkWritable(dir string) error {
	probe, err := os.CreateTemp(dir, ".imperk-update-*")
	if err != nil {
		return err
	}
	probe.Close()
	return os.Remove(probe.Name())
}

func (i *Installer) get(ctx context.Context, link string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	response, err := i.client().Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("download %s: %s", path.Base(link), response.Status)
	}
	return response, nil
}

// checksum reads the published SHA-256 of asset.
func (i *Installer) checksum(ctx context.Context, link, asset string) ([]byte, error) {
	response, err := i.get(ctx, link)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	lines := bufio.NewScanner(io.LimitReader(response.Body, maxSumsBytes))
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			sum, err := hex.DecodeString(fields[0])
			if err != nil || len(sum) != sha256.Size {
				return nil, fmt.Errorf("%s has an invalid sum for %s", checksumsFile, asset)
			}
			return sum, nil
		}
	}
	return nil, fmt.Errorf("%s does not list %s", checksumsFile, asset)
}

// download saves link in dir and checks its SHA-256.
func (i *Installer) download(ctx context.Context, link, dir string, want []byte) (string, error) {
	response, err := i.get(ctx, link)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	file, err := os.CreateTemp(dir, ".imperk-download-*")
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(response.Body, maxArchiveBytes+1))
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	switch {
	case err != nil:
	case written > maxArchiveBytes:
		err = errors.New("the download is too large")
	case !equalBytes(hash.Sum(nil), want):
		err = errors.New("the download does not match its published SHA-256 sum")
	}
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

func equalBytes(a, b []byte) bool {
	return len(a) == len(b) && string(a) == string(b)
}

// extractZipFile writes one file of a ZIP archive to destination.
func extractZipFile(archive, name, destination string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, entry := range reader.File {
		// Older PowerShell versions wrote backslashes into ZIP names.
		if strings.ReplaceAll(entry.Name, `\`, "/") != name {
			continue
		}
		source, err := entry.Open()
		if err != nil {
			return err
		}
		defer source.Close()
		return writeFile(destination, source, 0o755)
	}
	return fmt.Errorf("the package has no %s", path.Base(name))
}

// extractTar writes the file or folder root of a .tar.gz archive to
// destination, keeping file modes.
func extractTar(archive, root, destination string) error {
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer compressed.Close()
	reader := tar.NewReader(compressed)
	found := false
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(path.Clean(strings.TrimPrefix(header.Name, "./")), "/")
		if name != root && !strings.HasPrefix(name, root+"/") {
			continue
		}
		relative := strings.TrimPrefix(strings.TrimPrefix(name, root), "/")
		if strings.Contains("/"+relative+"/", "/../") {
			return fmt.Errorf("the package has an unsafe path: %s", header.Name)
		}
		out := filepath.Join(destination, filepath.FromSlash(relative))
		mode := os.FileMode(header.Mode).Perm()
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(out, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
				return err
			}
			if err := writeFile(out, reader, mode); err != nil {
				return err
			}
		default:
			return fmt.Errorf("the package has an unexpected entry: %s", header.Name)
		}
		found = true
	}
	if !found {
		return fmt.Errorf("the package has no %s", path.Base(root))
	}
	return nil
}

func writeFile(destination string, source io.Reader, mode os.FileMode) error {
	out, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode|0o200)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(source, maxArchiveBytes)); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// swap puts staged in place of target. The running program is renamed
// first, which every supported system allows, and is put back on failure.
func swap(target, staged string) error {
	old := target + oldSuffix
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if err := os.Rename(target, old); err != nil {
		return err
	}
	if err := os.Rename(staged, target); err != nil {
		os.Rename(old, target)
		return err
	}
	return nil
}

// launch starts the newly installed version.
func launch(goos, target string) error {
	var command *exec.Cmd
	if goos == "darwin" {
		command = exec.Command("open", "-n", target)
	} else {
		command = exec.Command(target)
		command.Dir = filepath.Dir(target)
	}
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}
