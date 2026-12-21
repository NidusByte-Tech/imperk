package ui

import (
	"context"
	"image/color"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/NidusByte-Tech/imperk/internal/clockfmt"
	"github.com/NidusByte-Tech/imperk/internal/power"
	"github.com/NidusByte-Tech/imperk/internal/timer"
	"github.com/NidusByte-Tech/imperk/internal/update"
	"github.com/NidusByte-Tech/imperk/packaging"
)

const settingsWidth = 470

const (
	timeFormatSystem = "system"
	timeFormat24     = "24"
	timeFormat12     = "12"
)

// Settings are the user's saved preferences. Fyne stores them in the user's
// configuration folder, so they survive moving the program.
type Settings struct {
	Theme         string // themeLight (default) or themeDark
	Language      string // languageEnglish (default) or languageTurkish
	TimeFormat    string // timeFormatSystem (default), timeFormat24 or timeFormat12
	WidgetOnStart bool   // switch to the widget when a timer starts
	CheckUpdates  bool   // check GitHub Releases when the app starts
	ForceClose    bool   // close apps that block shutdown or restart
	WarnBefore    bool   // send notifications shortly before the action
}

const (
	preferenceTheme         = "theme"
	preferenceLanguage      = "language"
	preferenceTimeFormat    = "timeFormat"
	preferenceWidgetOnStart = "widgetOnStart"
	preferenceCheckUpdates  = "checkUpdates"
	// preferenceUpdatesOn records that automatic checks were turned on once
	// for everyone, when they became the default.
	preferenceUpdatesOn  = "updatesOnByDefault"
	preferenceForceClose = "forceClose"
	preferenceWarnBefore = "warnBefore"
)

func loadSettings(preferences fyne.Preferences) Settings {
	settings := Settings{
		Theme:         preferences.StringWithFallback(preferenceTheme, themeLight),
		Language:      preferences.StringWithFallback(preferenceLanguage, languageEnglish),
		TimeFormat:    preferences.StringWithFallback(preferenceTimeFormat, timeFormatSystem),
		WidgetOnStart: preferences.BoolWithFallback(preferenceWidgetOnStart, false),
		CheckUpdates:  preferences.BoolWithFallback(preferenceCheckUpdates, true),
		ForceClose:    preferences.BoolWithFallback(preferenceForceClose, false),
		WarnBefore:    preferences.BoolWithFallback(preferenceWarnBefore, true),
	}
	if !preferences.Bool(preferenceUpdatesOn) {
		settings.CheckUpdates = true
		preferences.SetBool(preferenceCheckUpdates, true)
		preferences.SetBool(preferenceUpdatesOn, true)
	}
	if settings.Theme != themeDark {
		settings.Theme = themeLight
	}
	if settings.Language != languageTurkish {
		settings.Language = languageEnglish
	}
	if settings.TimeFormat != timeFormat24 && settings.TimeFormat != timeFormat12 {
		settings.TimeFormat = timeFormatSystem
	}
	return settings
}

func (s Settings) save(preferences fyne.Preferences) {
	preferences.SetString(preferenceTheme, s.Theme)
	preferences.SetString(preferenceLanguage, s.Language)
	preferences.SetString(preferenceTimeFormat, s.TimeFormat)
	preferences.SetBool(preferenceWidgetOnStart, s.WidgetOnStart)
	preferences.SetBool(preferenceCheckUpdates, s.CheckUpdates)
	preferences.SetBool(preferenceForceClose, s.ForceClose)
	preferences.SetBool(preferenceWarnBefore, s.WarnBefore)
}

// UpdateChecker finds the newest published release.
type UpdateChecker interface {
	Latest(context.Context) (update.Release, error)
}

// UpdateInstaller downloads a release and puts it in place of the running
// app. The returned function starts the new version.
type UpdateInstaller interface {
	Install(ctx context.Context, version string) (restart func() error, err error)
}

// Services are the parts of the app the Settings window talks to.
type Services struct {
	Version     string
	Updates     UpdateChecker
	Installer   UpdateInstaller
	ForceClose  func(bool)
	System12For func() bool // reads the system clock format
	// StartsAtLogin and SetStartAtLogin control opening at sign-in.
	StartsAtLogin   func() bool
	SetStartAtLogin func(bool) error
	// ReleaseInstance lets the updated copy start beside this one, and
	// RetakeInstance undoes it when that copy did not start.
	ReleaseInstance, RetakeInstance func()
	// ShowRequested reports that the user opened Imperk again.
	ShowRequested func() bool
}

// systemUses12Hour reads the system clock format; tests replace it so they
// do not depend on the machine's region settings.
var systemUses12Hour = clockfmt.System12Hour

func defaultServices() Services {
	return Services{Version: packaging.Version(), Updates: update.NewChecker(), Installer: update.NewInstaller(), System12For: systemUses12Hour}
}

// Connect adds the services the app's startup provides.
func (d *Desktop) Connect(add func(*Services)) { add(&d.services) }

// SetForceCloseHandler connects the force-close setting to the power service
// and applies the saved value.
func (d *Desktop) SetForceCloseHandler(apply func(bool)) {
	d.services.ForceClose = apply
	if apply != nil {
		apply(d.settings.ForceClose && power.ForceCloseSupported)
	}
}

type updateStatus int

const (
	updateIdle updateStatus = iota
	updateChecking
	updateLatest
	updateAvailable
	updateFailed
	updateInstalling
	updateInstallFailed
)

type updateState struct {
	status  updateStatus
	release update.Release
	// notified is the version the user was last told about, so an
	// automatic check does not repeat the same notification.
	notified string
}

// applyAppearance activates the saved language, palette, and clock format.
func (d *Desktop) applyAppearance() {
	language = d.settings.Language
	applyPalette(d.settings.Theme)
	clock12 = d.resolve12Hour()
	d.app.Settings().SetTheme(Theme())
}

func (d *Desktop) resolve12Hour() bool {
	switch d.settings.TimeFormat {
	case timeFormat12:
		return true
	case timeFormat24:
		return false
	}
	if d.services.System12For != nil {
		return d.services.System12For()
	}
	return false
}

func (d *Desktop) uses12Hour() bool { return clock12 }

// changeSettings saves new settings and redraws every open view when the
// language, theme, or clock format changed.
func (d *Desktop) changeSettings(change func(*Settings)) {
	previous := d.settings
	change(&d.settings)
	d.settings.save(d.app.Preferences())
	if d.settings.ForceClose != previous.ForceClose && d.services.ForceClose != nil {
		d.services.ForceClose(d.settings.ForceClose && power.ForceCloseSupported)
	}
	if d.settings.Theme != previous.Theme || d.settings.Language != previous.Language || d.settings.TimeFormat != previous.TimeFormat {
		d.applyAppearance()
		d.rebuild()
	}
}

// rebuild recreates the views in the active language and theme while keeping
// the user's choices and the running timer.
func (d *Desktop) rebuild() {
	if d.hours != nil {
		d.duration = [3]int{d.hours.value, d.minutes.value, d.seconds.value}
	}
	d.build()
	d.configureTray()
	if d.compactWindow != nil {
		d.buildCompact()
	}
	if d.aboutWindow != nil {
		window := d.aboutWindow
		d.aboutWindow = nil
		window.Close()
		d.showAbout()
	}
	if d.settingsWindow != nil {
		d.setSettingsContent()
	}
	if d.engine != nil {
		d.refresh(d.engine.Snapshot())
	} else {
		d.refreshEstimate()
	}
}

func (d *Desktop) showSettings() {
	if d.settingsWindow != nil {
		showRoundedWindow(d.settingsWindow)
		d.settingsWindow.RequestFocus()
		return
	}
	window := createWindow(d.app, "")
	d.settingsWindow = window
	window.SetPadded(false)
	window.SetFixedSize(true)
	window.SetOnClosed(func() {
		if d.settingsWindow == window {
			d.settingsWindow = nil
		}
	})
	d.setSettingsContent()
	window.CenterOnScreen()
	showRoundedWindow(window)
}

func (d *Desktop) setSettingsContent() {
	window := d.settingsWindow
	window.SetTitle(T("Settings"))
	close := newIconControl("x", T("Close Settings"), window.Close)
	header := inset(container.NewBorder(nil, nil, nil, container.New(layout.NewCustomPaddedLayout(7, 7, 0, 0), close),
		newWindowTitle(window, T("Settings"))), 0, 12)
	content := container.NewStack(background(), container.NewBorder(header, nil, nil, nil,
		container.New(layout.NewCustomPaddedLayout(2, 14, 14, 14), d.settingsBody())))
	setRoundedWindowContent(window, content)
	fitToContent(window, content, settingsWidth)
}

func (d *Desktop) settingsBody() fyne.CanvasObject {
	choose := func(options []string, selected int, apply func(int, *Settings)) fyne.CanvasObject {
		control := segmented(options, selected, func(index int) {
			d.changeSettings(func(s *Settings) { apply(index, s) })
		})
		width := float32(210)
		return container.New(layout.NewGridWrapLayout(fyne.NewSize(width, 34)), control)
	}
	appearance := choose([]string{T("Dark"), T("Light")}, boolIndex(d.settings.Theme == themeLight), func(i int, s *Settings) {
		s.Theme = []string{themeDark, themeLight}[i]
	})
	languages := choose([]string{"English", "Türkçe"}, boolIndex(d.settings.Language == languageTurkish), func(i int, s *Settings) {
		s.Language = []string{languageEnglish, languageTurkish}[i]
	})
	formats := []string{timeFormatSystem, timeFormat24, timeFormat12}
	formatIndex := 0
	for i, format := range formats {
		if format == d.settings.TimeFormat {
			formatIndex = i
		}
	}
	timeFormat := choose([]string{T("System"), T("24 h"), T("12 h")}, formatIndex, func(i int, s *Settings) {
		s.TimeFormat = formats[i]
	})
	countdownView := choose([]string{T("Big screen"), T("Widget")}, boolIndex(d.settings.WidgetOnStart), func(i int, s *Settings) {
		s.WidgetOnStart = i == 1
	})

	general := settingsCard(
		settingRow(T("Appearance"), "", appearance),
		settingRow(T("Language"), "", languages),
		settingRow(T("Time format"), T("System uses your computer's setting"), timeFormat),
		settingRow(T("When a timer starts"), T("Show the countdown here"), countdownView),
		settingRow(T("Start with the computer"), T("Opens in the system tray, so repeating schedules keep working."), d.startAtLoginToggle()),
	)

	automatic := newToggle(T("Check for updates automatically"), d.settings.CheckUpdates, func(enabled bool) {
		d.changeSettings(func(s *Settings) { s.CheckUpdates = enabled })
	})
	updates := settingsCard(
		container.NewBorder(nil, nil, nil, container.NewCenter(d.updateButton()), container.New(layout.NewCustomPaddedVBoxLayout(2),
			textLine(Tf("Version %s", d.services.Version), sizeBody, current.ink, true), d.updateMessage())),
		settingRow(T("Check automatically"), T("Looks for a new version when the app opens and once a day."), automatic),
	)

	forceNote := T("On shutdown or restart, apps that are still running are closed without waiting. Unsaved work in them will be lost.")
	force := newToggle(T("Force close open apps"), d.settings.ForceClose && power.ForceCloseSupported, func(enabled bool) {
		d.changeSettings(func(s *Settings) { s.ForceClose = enabled })
	})
	if !power.ForceCloseSupported {
		force.Disable()
		forceNote = T("Not available on this system.")
	}
	warn := newToggle(T("Warn before it runs"), d.settings.WarnBefore, func(enabled bool) {
		d.changeSettings(func(s *Settings) { s.WarnBefore = enabled })
	})
	powerCard := settingsCard(
		settingRow(T("Warn before it runs"), T("Notifies you 5 minutes and 1 minute before."), warn),
		settingRow(T("Force close open apps"), forceNote, force))

	return container.New(layout.NewCustomPaddedVBoxLayout(8),
		sectionTitle(T("General")), general,
		sectionTitle(T("Updates")), updates,
		sectionTitle(T("Power")), powerCard,
	)
}

func (d *Desktop) startAtLoginToggle() fyne.CanvasObject {
	on := d.services.StartsAtLogin != nil && d.services.StartsAtLogin()
	control := newToggle(T("Start with the computer"), on, func(enabled bool) {
		if err := d.services.SetStartAtLogin(enabled); err != nil {
			d.refreshSettings() // show what is really set
		}
	})
	if d.services.SetStartAtLogin == nil {
		control.Disable()
	}
	return control
}

func sectionTitle(text string) fyne.CanvasObject {
	return inset(textLine(upper(text), sizeCaption, current.muted, true), 2, 2)
}

func settingsCard(rows ...fyne.CanvasObject) fyne.CanvasObject {
	return glassPanel(container.New(layout.NewCustomPaddedVBoxLayout(10), rows...), 16, 12, 14)
}

// settingRow puts a title (and an optional note) on the left and the control
// on the right. Long notes wrap.
func settingRow(title, note string, control fyne.CanvasObject) fyne.CanvasObject {
	labels := container.New(layout.NewCustomPaddedVBoxLayout(1), textLine(title, sizeBody, current.ink, true))
	if note != "" {
		labels.Add(wrappedNote(note))
	}
	centered := container.NewVBox(layout.NewSpacer(), labels, layout.NewSpacer())
	return container.NewBorder(nil, nil, nil, container.NewCenter(control), centered)
}

func (d *Desktop) updateMessage() fyne.CanvasObject {
	note := func(text string, shade color.Color) fyne.CanvasObject { return textLine(text, 12, shade, false) }
	switch d.updates.status {
	case updateChecking:
		return note(T("Checking…"), current.muted)
	case updateLatest:
		return note(T("You have the latest version."), current.muted)
	case updateFailed:
		return note(T("Could not check for updates."), current.warnText)
	case updateAvailable:
		text := Tf("Version %s is available.", d.updates.release.Version)
		if d.services.Installer != nil && d.timerActive() {
			text = Tf("Version %s is ready. Cancel the timer to install it.", d.updates.release.Version)
		}
		return note(text, current.accent)
	case updateInstalling:
		return note(Tf("Downloading version %s…", d.updates.release.Version), current.muted)
	case updateInstallFailed:
		return container.New(layout.NewCustomPaddedHBoxLayout(4),
			container.NewCenter(note(T("Could not install the update."), current.warnText)),
			widget.NewHyperlink(T("Download"), d.releaseLink()),
		)
	default:
		return note(T("Check GitHub for a newer version."), current.muted)
	}
}

// updateButton checks for updates, or installs one that was found.
func (d *Desktop) updateButton() fyne.CanvasObject {
	switch status := d.updates.status; {
	case d.services.Installer != nil && (status == updateAvailable || status == updateInstallFailed):
		install := newPrimaryButton(T("Install"), "download", d.installUpdate)
		if d.timerActive() {
			install.Disable()
		}
		return install
	case d.services.Installer == nil && status == updateAvailable:
		return widget.NewHyperlink(T("Download"), d.releaseLink())
	case status == updateInstalling:
		installing := newPrimaryButton(T("Installing…"), "download", nil)
		installing.Disable()
		return installing
	}
	check := newGhostButton(T("Check now"), "refresh", func() { d.checkForUpdates(false) })
	if d.updates.status == updateChecking || d.services.Updates == nil {
		check.Disable()
	}
	return check
}

func (d *Desktop) releaseLink() *url.URL {
	link := update.ReleasesPage
	if d.updates.release.URL != "" {
		link = d.updates.release.URL
	}
	target, _ := url.Parse(link)
	return target
}

// timerActive reports whether a restart would lose a timer. A repeating
// schedule is saved, so it continues after one.
func (d *Desktop) timerActive() bool {
	if d.engine == nil {
		return false
	}
	snapshot := d.engine.Snapshot()
	return snapshot.Active() && snapshot.Repeat == timer.RepeatNone
}

// checkForUpdates asks GitHub for the newest release. A quiet check runs
// automatically and only notifies the user, once per version, when an update
// exists.
func (d *Desktop) checkForUpdates(quiet bool) {
	checker := d.services.Updates
	if checker == nil || d.updates.status == updateChecking || d.updates.status == updateInstalling {
		return
	}
	previous := d.updates
	d.updates.status = updateChecking
	d.refreshSettings()
	current := d.services.Version
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		release, err := checker.Latest(ctx)
		fyne.Do(func() {
			notified := previous.notified
			switch {
			case err != nil && quiet:
				d.updates = previous // an automatic check fails silently
			case err != nil:
				d.updates = updateState{status: updateFailed, notified: notified}
			case update.Newer(release.Version, current):
				if quiet && notified != release.Version {
					notified = release.Version
					message := Tf("Imperk %s is available. Open Settings to install it.", release.Version)
					if d.services.Installer == nil {
						message = Tf("Imperk %s is available. Open Settings to download it.", release.Version)
					}
					d.app.SendNotification(fyne.NewNotification(T("Update available"), message))
				}
				d.updates = updateState{status: updateAvailable, release: release, notified: notified}
			default:
				d.updates = updateState{status: updateLatest, notified: notified}
			}
			d.refreshSettings()
		})
	}()
}

// installUpdate downloads the release that was found, puts it in place of
// this copy, and restarts into it. A running timer would be lost, so the
// button is off while one runs.
func (d *Desktop) installUpdate() {
	installer := d.services.Installer
	if installer == nil || d.timerActive() || d.updates.status == updateInstalling {
		return
	}
	release := d.updates.release
	d.updates.status = updateInstalling
	d.refreshSettings()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		restart, err := installer.Install(ctx, release.Version)
		if err == nil {
			if d.services.ReleaseInstance != nil {
				d.services.ReleaseInstance()
			}
			if err = restart(); err != nil && d.services.RetakeInstance != nil {
				d.services.RetakeInstance()
			}
		}
		fyne.Do(func() {
			if err != nil {
				d.updates.status = updateInstallFailed
				d.refreshSettings()
				return
			}
			d.quit()
		})
	}()
}

// automaticUpdates checks once a day while the app runs, as long as
// automatic checks are on.
func (d *Desktop) automaticUpdates(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fyne.Do(func() {
				if d.settings.CheckUpdates {
					d.checkForUpdates(true)
				}
			})
		}
	}
}

func (d *Desktop) refreshSettings() {
	if d.settingsWindow != nil {
		d.setSettingsContent()
	}
}

func wrappedNote(text string) fyne.CanvasObject {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	label.Importance = widget.LowImportance
	label.SizeName = theme.SizeNameCaptionText
	return container.New(layout.NewCustomPaddedLayout(-7, -7, -8, 0), label)
}

func boolIndex(value bool) int {
	if value {
		return 1
	}
	return 0
}
