package ui

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/NidusByte-Tech/imperk/internal/power"
	"github.com/NidusByte-Tech/imperk/internal/timer"
	"github.com/NidusByte-Tech/imperk/internal/update"
)

func newSettingsTestDesktop(t *testing.T) (fyne.App, *Desktop) {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(func() {
		app.Quit()
		language = languageEnglish
		applyPalette(themeDark)
	})
	app.Settings().SetTheme(Theme())
	fyne.SetCurrentApp(serialApp{App: app, driver: &serialDriver{Driver: app.Driver()}})
	return app, New(app, nil)
}

// serialApp runs fyne.Do callbacks one at a time, as the real main thread does.
// The test driver runs each on its own goroutine, so a test could see a state
// change before the redraw that belongs to it.
type serialApp struct {
	fyne.App
	driver fyne.Driver
}

func (a serialApp) Driver() fyne.Driver { return a.driver }

type serialDriver struct {
	fyne.Driver
	mu sync.Mutex
}

func (d *serialDriver) DoFromGoroutine(fn func(), _ bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	fn()
}

func findControl(root fyne.CanvasObject, name string) *scheduleControl {
	var found *scheduleControl
	walkContents(root, func(object fyne.CanvasObject) {
		if control, ok := object.(*scheduleControl); ok && control.Text == name {
			found = control
		}
	})
	return found
}

func TestLanguageAndThemeChangesKeepChoicesAndPersist(t *testing.T) {
	app, d := newSettingsTestDesktop(t)
	d.minutes.setValue(45)
	d.showSettings()

	test.Tap(findControl(d.settingsWindow.Content(), "Türkçe"))
	if language != languageTurkish || d.startButton.Text != "Kapatmayı zamanla" {
		t.Fatalf("Turkish was not applied: start button %q", d.startButton.Text)
	}
	if d.minutes.value != 45 || d.minutes.digits.Text != "45" {
		t.Fatal("changing the language reset the delay")
	}
	if findControl(d.settingsWindow.Content(), "Açık") == nil {
		t.Fatal("the open Settings window was not translated")
	}

	test.Tap(findControl(d.settingsWindow.Content(), "Açık"))
	if current.variant != lightPalette.variant || ink != lightPalette.ink {
		t.Fatal("the light palette was not applied")
	}

	saved := loadSettings(app.Preferences())
	if saved.Language != languageTurkish || saved.Theme != themeLight {
		t.Fatalf("settings were not saved: %+v", saved)
	}
}

func TestTurkishViewsFit(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Preferences().SetString(preferenceLanguage, languageTurkish)
	defer func() { language = languageEnglish }()
	d := New(app, nil)
	if language != languageTurkish {
		t.Fatal("saved language was not loaded")
	}
	assertFits := func(name string, window fyne.Window, width, height float32) {
		t.Helper()
		if minimum := window.Content().MinSize(); minimum.Width > width || minimum.Height > height {
			t.Errorf("%s requires %v, window is %v", name, minimum, fyne.NewSize(width, height))
		}
	}
	assertFits("Turkish main window", d.window, fullWidth, fullHeight)
	d.buildCompact()
	d.refresh(timer.Snapshot{Action: timer.ActionRestart, Phase: timer.PhaseWarning,
		Remaining: 5 * time.Second, Initial: time.Minute, Target: time.Now()})
	assertFits("Turkish warning", d.window, fullWidth, fullHeight)
	assertFits("Turkish widget", d.compactWindow, compactWidth, compactHeight)
	d.showAbout()
	assertFits("Turkish About", d.aboutWindow, aboutWidth, aboutHeight)
	d.showSettings()
	assertFits("Turkish Settings", d.settingsWindow, settingsWidth, 660)
	if got := translateError("The system could not start the restart (exit status 5). Check that your account is allowed to do this."); got[:6] != "Sistem" {
		t.Fatalf("power failure was not translated: %q", got)
	}
}

func TestForceCloseSettingReachesPowerService(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	var applied []bool
	d.SetForceCloseHandler(func(force bool) { applied = append(applied, force) })
	d.showSettings()
	var force *toggle
	walkContents(d.settingsWindow.Content(), func(object fyne.CanvasObject) {
		if item, ok := object.(*toggle); ok && item.label == "Force close open apps" {
			force = item
		}
	})
	if force == nil {
		t.Fatal("force close option is missing")
	}
	if !power.ForceCloseSupported {
		if !force.Disabled() {
			t.Fatal("force close must be disabled where unsupported")
		}
		return
	}
	test.Tap(force)
	if len(applied) != 2 || applied[0] || !applied[1] || !d.settings.ForceClose {
		t.Fatalf("force close calls = %v", applied)
	}
}

type fakeChecker struct {
	release update.Release
	err     error
}

func (c fakeChecker) Latest(context.Context) (update.Release, error) { return c.release, c.err }

func TestUpdateCheckReportsEachOutcome(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	d.services.Version = "1.0.0"
	for _, test := range []struct {
		checker fakeChecker
		want    updateStatus
	}{
		{fakeChecker{release: update.Release{Version: "1.0.1", URL: update.ReleasesPage}}, updateAvailable},
		{fakeChecker{release: update.Release{Version: "1.0.0"}}, updateLatest},
		{fakeChecker{err: errors.New("offline")}, updateFailed},
	} {
		d.updates = updateState{}
		d.services.Updates = test.checker
		d.checkForUpdates(false)
		waitForUpdate(t, d, updateChecking)
		if d.updates.status != test.want {
			t.Fatalf("status = %v, want %v", d.updates.status, test.want)
		}
	}
}

func TestSystemTimeFormatFollowsTheComputer(t *testing.T) {
	previous := systemUses12Hour
	systemUses12Hour = func() bool { return true }
	defer func() { systemUses12Hour = previous; clock12 = false }()
	app := test.NewApp()
	defer app.Quit()
	d := New(app, nil)
	if !d.uses12Hour() || d.clockIn.hour.maximum != 12 {
		t.Fatal("the System time format did not follow a 12-hour computer")
	}
	d.changeSettings(func(s *Settings) { s.TimeFormat = timeFormat24 })
	if d.uses12Hour() || d.clockIn.hour.maximum != 23 {
		t.Fatal("choosing 24 h did not override the system setting")
	}
}

func TestSettingsAndAboutFitTheirContent(t *testing.T) {
	for _, lang := range []string{languageEnglish, languageTurkish} {
		app := test.NewApp()
		app.Preferences().SetString(preferenceLanguage, lang)
		d := New(app, nil)
		d.showSettings()
		d.showAbout()
		for name, window := range map[string]fyne.Window{"Settings": d.settingsWindow, "About": d.aboutWindow} {
			got, want := window.Canvas().Size().Height, window.Content().MinSize().Height
			if got-want > 1 || want-got > 1 {
				t.Errorf("%s (%s) is %.0f px tall for %.0f px of content", name, lang, got, want)
			}
		}
		app.Quit()
	}
	language = languageEnglish
}

type fakeInstaller struct {
	installed *string
	restarted *bool
	err       error
}

func (i fakeInstaller) Install(_ context.Context, version string) (func() error, error) {
	if i.err != nil {
		return nil, i.err
	}
	*i.installed = version
	return func() error { *i.restarted = true; return nil }, nil
}

// waitOnMain waits until done holds, checking it on the Fyne main thread,
// where the update callbacks change the state and redraw Settings together.
func waitOnMain(t *testing.T, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var ok bool
		fyne.DoAndWait(func() { ok = done() })
		if ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the update to finish")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForUpdate(t *testing.T, d *Desktop, busy updateStatus) {
	t.Helper()
	waitOnMain(t, func() bool { return d.updates.status != busy })
}

func TestInstallButtonInstallsAndRestarts(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	var installed string
	var restarted bool
	d.services.Version = "1.0.0"
	d.services.Updates = fakeChecker{release: update.Release{Version: "1.2.0", URL: update.ReleasesPage}}
	d.services.Installer = fakeInstaller{installed: &installed, restarted: &restarted}
	d.showSettings()
	d.checkForUpdates(false)
	waitForUpdate(t, d, updateChecking)
	var install *pillButton
	walkContents(d.settingsWindow.Content(), func(object fyne.CanvasObject) {
		if button, ok := object.(*pillButton); ok && button.Text == "Install" {
			install = button
		}
	})
	if install == nil || install.Disabled() {
		t.Fatalf("no usable Install button for an available update (status %v)", d.updates.status)
	}
	test.Tap(install)
	waitOnMain(t, func() bool { return d.closing })
	if installed != "1.2.0" || !restarted || !d.closing {
		t.Fatalf("installed %q, restarted %v, closing %v", installed, restarted, d.closing)
	}
}

func TestFailedInstallOffersTheDownloadPage(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	d.services.Version = "1.0.0"
	d.services.Updates = fakeChecker{release: update.Release{Version: "1.2.0", URL: update.ReleasesPage}}
	d.services.Installer = fakeInstaller{err: errors.New("read-only folder")}
	d.showSettings()
	d.checkForUpdates(false)
	waitForUpdate(t, d, updateChecking)
	d.installUpdate()
	waitForUpdate(t, d, updateInstalling)
	if d.updates.status != updateInstallFailed || d.closing {
		t.Fatalf("status = %v, closing = %v", d.updates.status, d.closing)
	}
	// Settings is rebuilt on the main thread once the status changes.
	waitOnMain(t, func() bool {
		var link *widget.Hyperlink
		walkContents(d.settingsWindow.Content(), func(object fyne.CanvasObject) {
			if item, ok := object.(*widget.Hyperlink); ok {
				link = item
			}
		})
		return link != nil && link.URL.String() == update.ReleasesPage
	})
}

func TestQuietCheckNotifiesOncePerVersion(t *testing.T) {
	_, d := newSettingsTestDesktop(t)
	d.services.Version = "1.0.0"
	d.services.Updates = fakeChecker{release: update.Release{Version: "1.2.0"}}
	for range 2 {
		d.checkForUpdates(true)
		waitForUpdate(t, d, updateChecking)
	}
	if d.updates.notified != "1.2.0" || d.updates.status != updateAvailable {
		t.Fatalf("updates = %+v", d.updates)
	}
	d.services.Updates = fakeChecker{err: errors.New("offline")}
	d.checkForUpdates(true)
	waitForUpdate(t, d, updateChecking)
	if d.updates.status != updateAvailable {
		t.Fatalf("a failed automatic check replaced a found update: %v", d.updates.status)
	}
}

func TestUpdateChecksAreOnByDefault(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	if !loadSettings(app.Preferences()).CheckUpdates {
		t.Fatal("automatic checks are off for a new user")
	}
	// Earlier versions saved "off" as their default; it is turned on once.
	app.Preferences().SetBool(preferenceCheckUpdates, false)
	app.Preferences().RemoveValue(preferenceUpdatesOn)
	if !loadSettings(app.Preferences()).CheckUpdates {
		t.Fatal("automatic checks were not turned on for an earlier user")
	}
	app.Preferences().SetBool(preferenceCheckUpdates, false)
	if loadSettings(app.Preferences()).CheckUpdates {
		t.Fatal("turning automatic checks off later is not kept")
	}
}
