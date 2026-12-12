package ui

import (
	"context"
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/berksemerci/pc-closer-timer/internal/power"
	"github.com/berksemerci/pc-closer-timer/internal/timer"
	"github.com/berksemerci/pc-closer-timer/internal/update"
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
	return app, New(app, nil)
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
	assertFits("Turkish Settings", d.settingsWindow, settingsWidth, 600)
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
		deadline := time.Now().Add(2 * time.Second)
		for d.updates.status == updateChecking && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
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
