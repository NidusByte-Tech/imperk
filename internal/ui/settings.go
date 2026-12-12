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

	"github.com/berksemerci/pc-closer-timer/internal/clockfmt"
	"github.com/berksemerci/pc-closer-timer/internal/power"
	"github.com/berksemerci/pc-closer-timer/internal/update"
	"github.com/berksemerci/pc-closer-timer/packaging"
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
}

const (
	preferenceTheme         = "theme"
	preferenceLanguage      = "language"
	preferenceTimeFormat    = "timeFormat"
	preferenceWidgetOnStart = "widgetOnStart"
	preferenceCheckUpdates  = "checkUpdates"
	preferenceForceClose    = "forceClose"
)

func loadSettings(preferences fyne.Preferences) Settings {
	settings := Settings{
		Theme:         preferences.StringWithFallback(preferenceTheme, themeLight),
		Language:      preferences.StringWithFallback(preferenceLanguage, languageEnglish),
		TimeFormat:    preferences.StringWithFallback(preferenceTimeFormat, timeFormatSystem),
		WidgetOnStart: preferences.BoolWithFallback(preferenceWidgetOnStart, false),
		CheckUpdates:  preferences.BoolWithFallback(preferenceCheckUpdates, false),
		ForceClose:    preferences.BoolWithFallback(preferenceForceClose, false),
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
}

// UpdateChecker finds the newest published release.
type UpdateChecker interface {
	Latest(context.Context) (update.Release, error)
}

// Services are the parts of the app the Settings window talks to.
type Services struct {
	Version     string
	Updates     UpdateChecker
	ForceClose  func(bool)
	System12For func() bool // reads the system clock format
}

// systemUses12Hour reads the system clock format; tests replace it so they
// do not depend on the machine's region settings.
var systemUses12Hour = clockfmt.System12Hour

func defaultServices() Services {
	return Services{Version: packaging.Version(), Updates: update.NewChecker(), System12For: systemUses12Hour}
}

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
)

type updateState struct {
	status  updateStatus
	release update.Release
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
	)

	check := newGhostButton(T("Check now"), "refresh", func() { d.checkForUpdates(false) })
	check.danger = false
	if d.updates.status == updateChecking || d.services.Updates == nil {
		check.Disable()
	}
	automatic := newToggle(T("Check for updates when the app starts"), d.settings.CheckUpdates, func(enabled bool) {
		d.changeSettings(func(s *Settings) { s.CheckUpdates = enabled })
	})
	updates := settingsCard(
		container.NewBorder(nil, nil, nil, container.NewCenter(check), container.New(layout.NewCustomPaddedVBoxLayout(2),
			textLine(Tf("Version %s", d.services.Version), sizeBody, current.ink, true), d.updateMessage())),
		settingRow(T("Check at startup"), T("Looks for a new version when the app opens."), automatic),
	)

	forceNote := T("On shutdown or restart, apps that are still running are closed without waiting. Unsaved work in them will be lost.")
	force := newToggle(T("Force close open apps"), d.settings.ForceClose && power.ForceCloseSupported, func(enabled bool) {
		d.changeSettings(func(s *Settings) { s.ForceClose = enabled })
	})
	if !power.ForceCloseSupported {
		force.Disable()
		forceNote = T("Not available on this system.")
	}
	powerCard := settingsCard(settingRow(T("Force close open apps"), forceNote, force))

	return container.New(layout.NewCustomPaddedVBoxLayout(8),
		sectionTitle(T("General")), general,
		sectionTitle(T("Updates")), updates,
		sectionTitle(T("Power")), powerCard,
	)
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
		link := update.ReleasesPage
		if d.updates.release.URL != "" {
			link = d.updates.release.URL
		}
		target, _ := url.Parse(link)
		return container.New(layout.NewCustomPaddedHBoxLayout(4),
			container.NewCenter(textLine(Tf("Version %s is available.", d.updates.release.Version), 12, current.accent, true)),
			widget.NewHyperlink(T("Download"), target),
		)
	default:
		return note(T("Check GitHub for a newer version."), current.muted)
	}
}

// checkForUpdates asks GitHub for the newest release. A quiet check runs at
// startup and only notifies the user when an update exists.
func (d *Desktop) checkForUpdates(quiet bool) {
	checker := d.services.Updates
	if checker == nil || d.updates.status == updateChecking {
		return
	}
	d.updates.status = updateChecking
	d.refreshSettings()
	current := d.services.Version
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		release, err := checker.Latest(ctx)
		fyne.Do(func() {
			switch {
			case err != nil:
				d.updates = updateState{status: updateFailed}
			case update.Newer(release.Version, current):
				d.updates = updateState{status: updateAvailable, release: release}
				if quiet {
					d.app.SendNotification(fyne.NewNotification(T("Update available"),
						Tf("PC Closer %s is available. Open Settings to download it.", release.Version)))
				}
			default:
				d.updates = updateState{status: updateLatest}
			}
			d.refreshSettings()
		})
	}()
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
