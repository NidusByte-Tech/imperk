package ui

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/berksemerci/pc-closer/assets"
	"github.com/berksemerci/pc-closer/internal/timer"
)

const (
	fullWidth     = 624
	fullHeight    = 256
	compactWidth  = 350
	compactHeight = 52

	ringSize = 168
	// completeTimeout returns to the main screen when a finished action did
	// not end the session, for example after waking from sleep.
	completeTimeout = 20 * time.Second
)

type Desktop struct {
	app    fyne.App
	window fyne.Window
	engine *timer.Engine

	cancelUpdates  context.CancelFunc
	closing        bool
	compact        bool
	compactWindow  fyne.Window
	aboutWindow    fyne.Window
	settingsWindow fyne.Window

	settings Settings
	services Services
	updates  updateState

	action      timer.Action
	mode        timer.Mode
	startButton *pillButton
	hours       *numberStepper
	minutes     *numberStepper
	seconds     *numberStepper
	clockHour   int
	clockMinute int
	duration    [3]int // hours, minutes, seconds kept across rebuilds
	clockIn     *clockInput
	durationBox *fyne.Container
	clockBox    *fyne.Container
	errorLabel  *widget.Label
	estimate    *canvas.Text
	feedback    *fyne.Container

	titleControls []*scheduleControl
	titleText     *canvas.Text
	stage         *fyne.Container
	slide         *slideLayout
	slideStop     func()
	idleView      fyne.CanvasObject
	runningView   fyne.CanvasObject

	ringGlow     *canvas.RadialGradient
	ringTrack    *canvas.Arc
	progress     *canvas.Arc
	timeLabel    *canvas.Text
	ringCaption  *canvas.Text
	summaryCard  *canvas.Rectangle
	summaryBox   *fyne.Container
	pillBack     *canvas.Rectangle
	pillIcon     *canvas.Image
	pillText     *canvas.Text
	runningTitle *canvas.Text
	statusLabel  *canvas.Text
	targetKey    *canvas.Text
	targetLabel  *canvas.Text
	cancel       *pillButton

	spread    *spreadEffect
	cancelled bool // the red "cancelled" screen is showing
	stopAfter func()

	doneLayer   *fyne.Container
	doneWash    *canvas.LinearGradient
	doneText    *canvas.Text
	doneSpinner *spinner
	doneStops   []func()
	doneSince   time.Time

	last       timer.Snapshot
	widgetView *compactWidget
}

func New(app fyne.App, engine *timer.Engine) *Desktop {
	window := createWindow(app, "PC Closer")
	window.Resize(fyne.NewSize(fullWidth, fullHeight))
	window.SetFixedSize(true)
	window.CenterOnScreen()
	window.SetPadded(false)

	d := &Desktop{app: app, window: window, engine: engine, services: defaultServices()}
	d.settings = loadSettings(app.Preferences())
	d.applyAppearance()
	d.action, d.mode = timer.ActionShutdown, timer.ModeDuration
	d.duration = [3]int{1, 30, 0}
	d.clockHour, d.clockMinute = 23, 30
	d.build()
	d.configureTray()
	window.SetCloseIntercept(d.quit)
	return d
}

func (d *Desktop) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	d.cancelUpdates = cancel
	go d.updateLoop(ctx)
	go d.automaticUpdates(ctx)
	if cleaner, ok := d.services.Installer.(interface{ CleanUp() }); ok {
		// The copy an update replaced may still be closing; wait for it.
		time.AfterFunc(5*time.Second, cleaner.CleanUp)
	}
	if d.settings.CheckUpdates {
		d.checkForUpdates(true)
	}
	showRoundedWindow(d.window)
	d.app.Run()
}

func (d *Desktop) Close() {
	if d.cancelUpdates != nil {
		d.cancelUpdates()
	}
}

func (d *Desktop) build() {
	d.resetEffects()
	widgetToggle := newToolbarControl(T("Widget"), "widget", d.toggleCompact)
	settings := newToolbarControl(T("Settings"), "gear", d.showSettings)
	about := newToolbarControl(T("About"), "info", d.showAbout)
	titleBar, controls := d.titleBar(d.window, "PC Closer", widgetToggle, settings, about)
	d.titleControls = controls
	header := inset(titleBar, 0, 12)

	d.startButton = newPrimaryButton("", "timer", d.start)
	d.idleView = d.buildIdleView()
	d.runningView = d.buildRunningView()

	d.slide = &slideLayout{}
	d.stage = container.New(d.slide, d.idleView, d.runningView)
	// Border adds theme padding below the header; pull the body up to match.
	body := container.New(layout.NewCustomPaddedLayout(-4, 12, 12, 12), d.stage)
	main := container.NewBorder(header, nil, nil, nil, body)

	d.spread = newSpreadEffect()
	d.doneLayer = d.buildDoneLayer()
	setRoundedWindowContent(d.window, container.NewStack(background(), d.spread.layer, main, d.doneLayer))
	d.last = timer.Snapshot{}
}

func (d *Desktop) buildIdleView() fyne.CanvasObject {
	actions := d.actionCards()
	actionPane := container.New(layout.NewCustomPaddedVBoxLayout(4),
		inset(textLine(upper(T("Power action")), sizeCaption, current.muted, true), 0, 4),
		actions,
	)

	d.hours = newNumberStepper("Hours", d.duration[0], 23, d.refreshEstimate)
	d.minutes = newNumberStepper("Minutes", d.duration[1], 59, d.refreshEstimate)
	d.seconds = newNumberStepper("Seconds", d.duration[2], 59, d.refreshEstimate)
	d.durationBox = container.NewGridWithColumns(3, d.hours.content, d.minutes.content, d.seconds.content)
	d.clockIn = d.newClockInput()
	d.clockBox = container.NewBorder(nil, nil, inset(d.clockIn.content, 6, 4), nil)

	d.errorLabel = widget.NewLabel("")
	d.errorLabel.Wrapping = fyne.TextWrapWord
	d.errorLabel.Importance = widget.DangerImportance
	d.errorLabel.Hide()
	d.estimate = textLine("", sizeBody, current.ink, true)
	d.feedback = inset(container.New(layout.NewCustomPaddedHBoxLayout(10),
		container.NewCenter(textLine(T("Runs around"), sizeCaption, current.muted, false)), container.NewCenter(d.estimate)), 2, 2)

	modeSelector := d.modeSelector()
	if d.mode == timer.ModeClock {
		d.durationBox.Hide()
	} else {
		d.clockBox.Hide()
	}
	formSpace := canvas.NewRectangle(color.Transparent)
	formSpace.SetMinSize(d.durationBox.MinSize().Max(d.clockBox.MinSize()))
	timing := container.New(layout.NewCustomPaddedVBoxLayout(4),
		modeSelector,
		container.NewStack(formSpace, d.durationBox, d.clockBox),
		container.NewStack(d.feedback, container.New(layout.NewCustomPaddedLayout(-6, -6, -4, -4), d.errorLabel)),
	)
	schedulePane := glassPanel(container.NewBorder(timing, d.startButton, nil, nil), radiusPanel, 8, 12)
	return container.NewBorder(nil, nil, container.New(layout.NewCustomPaddedLayout(0, 0, 0, 12), actionPane), nil, schedulePane)
}

func (d *Desktop) buildRunningView() fyne.CanvasObject {
	d.ringGlow = canvas.NewRadialGradient(withAlpha(current.accent, 56), withAlpha(current.accent, 0))
	d.ringTrack = canvas.NewArc(0, 360, .905, current.track)
	d.progress = canvas.NewArc(0, 0, .905, current.accent)
	d.progress.CornerRadius = 4
	d.timeLabel = textLine("00:00:00", sizeCountdown, current.ink, false)
	d.timeLabel.TextStyle = fyne.TextStyle{Monospace: true}
	d.ringCaption = textLine(upper(T("TIME REMAINING")), 10, current.muted, true)
	ringBounds := canvas.NewRectangle(color.Transparent)
	ringBounds.SetMinSize(fyne.NewSquareSize(ringSize))
	ring := container.NewStack(ringBounds, d.ringTrack, d.progress, container.NewCenter(container.New(layout.NewCustomPaddedVBoxLayout(2),
		container.NewCenter(d.timeLabel), container.NewCenter(d.ringCaption),
	)))
	glowBounds := canvas.NewRectangle(color.Transparent)
	glowBounds.SetMinSize(fyne.NewSize(tileWidth, ringSize))
	ringArea := container.NewStack(glowBounds, container.NewCenter(container.New(layout.NewGridWrapLayout(fyne.NewSquareSize(176)), d.ringGlow)), container.NewCenter(ring))

	d.pillBack = canvas.NewRectangle(color.Transparent)
	d.pillBack.CornerRadius = 10
	d.pillIcon = iconImage("power", current.accent, 12)
	d.pillText = textLine("", sizeCaption, current.accent, true)
	pill := container.NewHBox(container.NewStack(d.pillBack, inset(container.New(layout.NewCustomPaddedHBoxLayout(5),
		container.NewCenter(d.pillIcon), container.NewCenter(d.pillText)), 3, 9)))
	d.runningTitle = textLine(T("Timer scheduled"), sizeSection, current.ink, true)
	d.statusLabel = textLine(T("The action will start when the timer reaches zero."), 12, current.muted, false)
	d.targetKey = textLine(T("Scheduled for"), sizeCaption, current.muted, false)
	d.targetLabel = textLine("", 14, current.ink, true)
	d.cancel = newGhostButton(T("Cancel timer"), "circlex", d.cancelTimer)
	d.summaryBox = container.New(layout.NewCustomPaddedVBoxLayout(3),
		pill,
		inset(d.runningTitle, 3, 0),
		d.statusLabel,
		inset(container.New(layout.NewCustomPaddedHBoxLayout(10), container.NewCenter(d.targetKey), d.targetLabel), 6, 0),
	)
	card := glassPanel(container.NewBorder(d.summaryBox, d.cancel, nil, nil), radiusPanel, 12, 14)
	d.summaryCard = card.Objects[0].(*canvas.Rectangle)
	return container.NewBorder(nil, nil, container.New(layout.NewCustomPaddedLayout(0, 0, 0, 12), ringArea), nil, card)
}

func (d *Desktop) buildDoneLayer() *fyne.Container {
	d.doneWash = canvas.NewLinearGradient(withAlpha(doneGray, 0), withAlpha(doneDeep, 0), 315)
	d.doneSpinner = newSpinner(26, withAlpha(white, 230))
	d.doneText = textLine("", 22, withAlpha(white, 0), true)
	brand := container.New(layout.NewCustomPaddedHBoxLayout(8), brandLogo(22), container.NewCenter(textLine("PC Closer", sizeCardTitle, white, true)))
	center := container.NewCenter(container.New(layout.NewCustomPaddedVBoxLayout(12),
		container.NewCenter(d.doneSpinner), container.NewCenter(d.doneText)))
	layer := container.NewStack(d.doneWash, container.NewBorder(inset(container.NewHBox(brand), 10, 16), nil, nil, nil, center))
	layer.Hide()
	return layer
}

func (d *Desktop) configureTray() {
	desktopApp, ok := d.app.(desktop.App)
	if !ok {
		return
	}
	desktopApp.SetSystemTrayMenu(fyne.NewMenu("PC Closer",
		fyne.NewMenuItem(T("Show PC Closer"), func() {
			window := d.window
			if d.compact {
				window = d.compactWindow
			}
			showRoundedWindow(window)
			window.RequestFocus()
		}),
		fyne.NewMenuItem(T("Quit"), d.quit),
	))
	window := d.window
	if d.compact && d.compactWindow != nil {
		window = d.compactWindow
	}
	desktopApp.SetSystemTrayWindow(window)
}

func (d *Desktop) start() {
	d.showError("")
	d.commitFields()
	snapshot, err := d.engine.Start(context.Background(), d.scheduleRequest())
	if err != nil {
		d.showError(translateError(err.Error()))
		return
	}
	d.refresh(snapshot)
	if d.settings.WidgetOnStart && !d.compact {
		d.toggleCompact()
	}
}

// commitFields applies anything still being typed into a time field.
func (d *Desktop) commitFields() {
	if c := d.window.Canvas(); c != nil {
		if _, typing := c.Focused().(*digitField); typing {
			c.Unfocus()
		}
	}
}

func (d *Desktop) scheduleRequest() timer.Request {
	request := timer.Request{Action: d.action, Mode: d.mode}
	if d.mode == timer.ModeClock {
		request.Hour, request.Minute = d.clockHour, d.clockMinute
	} else {
		request.Duration = time.Duration(d.hours.value)*time.Hour + time.Duration(d.minutes.value)*time.Minute +
			time.Duration(d.seconds.value)*time.Second
	}
	return request
}

func (d *Desktop) refreshEstimate() {
	value := T("Choose a delay greater than zero.")
	if target, err := d.scheduleRequest().TargetAt(time.Now()); err == nil {
		value = formatTarget(target)
	}
	if setText(d.estimate, value) && d.feedback != nil {
		d.feedback.Refresh()
	}
}

func (d *Desktop) updateLoop(ctx context.Context) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.engine.Reconcile(ctx)
			fyne.Do(func() {
				if ctx.Err() == nil {
					d.refresh(d.engine.Snapshot())
				}
			})
		}
	}
}

// secondsLeft rounds the remaining time up to whole seconds.
func secondsLeft(snapshot timer.Snapshot) int {
	return int(math.Ceil(max(0, snapshot.Remaining).Seconds()))
}

// warningTone returns the final-seconds color: yellow from 10 to 4 seconds,
// red from 3 to 0, or false outside the warning.
func warningTone(snapshot timer.Snapshot) (color.NRGBA, bool) {
	if snapshot.Phase != timer.PhaseWarning {
		return color.NRGBA{}, false
	}
	if secondsLeft(snapshot) <= 3 {
		return ringRed, true
	}
	return warnYellow, true
}

func (d *Desktop) refresh(snapshot timer.Snapshot) {
	if snapshot.Error != "" {
		d.showError(translateError(snapshot.Error))
	}
	result := formatDuration(snapshot.Remaining)
	fraction := progressFraction(snapshot)
	if d.widgetView != nil {
		d.widgetView.refresh(snapshot, result, fraction)
	}
	if d.cancelled {
		return
	}
	running := snapshot.Active() || snapshot.Phase == timer.PhaseComplete
	if running {
		d.slideTo(1)
		d.updateRunning(snapshot, result, fraction)
	} else {
		d.slideTo(0)
		d.refreshEstimate()
	}
	if snapshot.Phase == timer.PhaseComplete {
		d.showDone(snapshot.Action)
		if !d.doneSince.IsZero() && time.Since(d.doneSince) > completeTimeout && d.engine != nil {
			d.hideDone()
			d.refresh(d.engine.Cancel())
		}
	} else {
		d.hideDone()
	}
	d.last = snapshot
}

func (d *Desktop) updateRunning(snapshot timer.Snapshot, result string, fraction float32) {
	option := optionFor(snapshot.Action)
	tone := color.NRGBA(withAlpha(option.tone, 255))
	ringColor := tone
	if warning, ok := warningTone(snapshot); ok {
		ringColor = warning
	}
	if d.timeLabel.Text != result {
		d.timeLabel.Text = result
		d.timeLabel.Refresh()
	}
	d.targetLabel.Text = formatTarget(snapshot.Target)
	d.targetLabel.Refresh()
	d.progress.EndAngle = 360 * fraction
	if d.progress.FillColor != color.Color(ringColor) {
		d.progress.FillColor = ringColor
		d.ringGlow.StartColor = withAlpha(ringColor, 56)
		d.ringGlow.EndColor = withAlpha(ringColor, 0)
		d.ringGlow.Refresh()
	}
	d.progress.Refresh()

	action := actionName(snapshot.Action)
	title := T(action + " scheduled")
	description := T("The action will start when the timer reaches zero.")
	if snapshot.Phase == timer.PhaseWarning {
		title = T(action + " starts soon")
		description = T("Less than 10 seconds left. You can still cancel.")
	}
	changed := setText(d.runningTitle, title)
	changed = setText(d.statusLabel, description) || changed
	changed = setText(d.pillText, T(action+" (noun)")) || changed
	if changed {
		d.summaryBox.Refresh()
	}
	d.pillText.Color = tone
	d.pillBack.FillColor = tinted(tone, 41)
	d.pillIcon.Resource = assets.Icon(option.icon, tone)
	d.pillText.Refresh()
	d.pillBack.Refresh()
	d.pillIcon.Refresh()
}

// setText updates a text and reports whether it changed; the caller then
// refreshes the container so the new width is laid out.
func setText(text *canvas.Text, value string) bool {
	if text.Text == value {
		return false
	}
	text.Text = value
	text.Refresh()
	return true
}

// slideTo moves between the scheduling view (0) and the countdown (1).
func (d *Desktop) slideTo(target float32) {
	if d.slide == nil || d.slide.offset == target {
		return
	}
	if d.slideStop != nil {
		d.slideStop()
	}
	from := d.slide.offset
	d.slideStop = animate(450*time.Millisecond, fyne.AnimationEaseOut, func(progress float32) {
		d.slide.offset = lerp(from, target, progress)
		d.stage.Refresh()
	})
}

func progressFraction(snapshot timer.Snapshot) float32 {
	if snapshot.Initial <= 0 {
		return 0
	}
	return float32(max(0, min(1, 1-float64(snapshot.Remaining)/float64(snapshot.Initial))))
}

// cancelTimer cancels at once, then plays the cancel screen: red spreads from
// the button, the card says which action was cancelled, and the window
// slides back to scheduling while the red fades.
func (d *Desktop) cancelTimer() {
	d.showError("")
	action := d.last.Action
	snapshot := d.engine.Cancel()
	if d.cancelled || action == "" {
		d.refresh(snapshot)
		return
	}
	d.cancelled = true
	d.hideDone()
	d.cancel.Disable()
	origin := fyne.CurrentApp().Driver().AbsolutePositionForObject(d.cancel).Add(fyne.NewPos(d.cancel.Size().Width/2, d.cancel.Size().Height/2))
	d.spread.play(origin, d.window.Canvas().Size(), func() { d.setCancelledLook(true, action) })
	d.stopAfter = after(1900*time.Millisecond, func() {
		d.slideTo(0)
		d.spread.fade(450*time.Millisecond, func() {
			d.cancelled = false
			d.setCancelledLook(false, action)
			d.refresh(d.engine.Snapshot())
		})
	})
	if !animationsEnabled() {
		d.spread.reset()
		d.cancelled = false
		d.setCancelledLook(false, action)
		d.refresh(d.engine.Snapshot())
	}
}

// setCancelledLook switches the countdown to white-on-red and back.
func (d *Desktop) setCancelledLook(on bool, action timer.Action) {
	tone := optionFor(action).tone
	name := actionName(action)
	if on {
		setText(d.runningTitle, T(name+" canceled"))
		setText(d.statusLabel, T(name+" canceled detail"))
		d.summaryBox.Refresh()
		d.cancel.SetText(T("Returning to the main screen…"))
		d.cancel.inverted = true
		d.cancel.Disable()
		for _, text := range []*canvas.Text{d.runningTitle, d.targetLabel, d.timeLabel, d.pillText} {
			text.Color = white
		}
		for _, text := range []*canvas.Text{d.statusLabel, d.targetKey, d.ringCaption} {
			text.Color = withAlpha(white, 205)
		}
		d.summaryCard.FillColor, d.summaryCard.StrokeColor = withAlpha(white, 31), withAlpha(white, 64)
		d.summaryCard.Shadow = canvas.Shadow{}
		d.pillBack.FillColor = withAlpha(white, 51)
		d.pillIcon.Resource = assets.Icon(optionFor(action).icon, white)
		d.progress.FillColor, d.ringTrack.FillColor = white, withAlpha(white, 51)
		d.ringGlow.Hide()
	} else {
		d.cancel.SetText(T("Cancel timer"))
		d.cancel.inverted = false
		d.cancel.Enable()
		d.runningTitle.Color, d.targetLabel.Color, d.timeLabel.Color = current.ink, current.ink, current.ink
		d.statusLabel.Color, d.targetKey.Color, d.ringCaption.Color = current.muted, current.muted, current.muted
		d.pillText.Color = tone
		d.summaryCard.FillColor, d.summaryCard.StrokeColor = current.panel, current.panelStroke
		d.summaryCard.Shadow = canvas.Shadow{Color: current.shadow, BlurRadius: 22, Offset: fyne.NewPos(0, 8), Variant: canvas.DropShadow}
		d.pillBack.FillColor = tinted(tone, 41)
		d.pillIcon.Resource = assets.Icon(optionFor(action).icon, tone)
		d.ringTrack.FillColor = current.track
		d.ringGlow.Show()
	}
	for _, control := range d.titleControls {
		control.light = on
		control.Refresh()
	}
	d.titleText.Color = current.ink
	if on {
		d.titleText.Color = white
	}
	for _, object := range []fyne.CanvasObject{d.runningTitle, d.statusLabel, d.targetLabel, d.targetKey, d.timeLabel, d.ringCaption,
		d.pillText, d.pillBack, d.pillIcon, d.summaryCard, d.progress, d.ringTrack, d.cancel, d.titleText} {
		object.Refresh()
	}
}

// showDone fades the window to gray and shows which action is starting.
func (d *Desktop) showDone(action timer.Action) {
	if d.doneLayer.Visible() {
		return
	}
	d.doneSince = time.Now()
	doing := T(actionName(action) + " (doing)")
	d.doneText.Text = doing + "…"
	d.doneSpinner.Hide()
	d.doneLayer.Show()
	d.doneStops = append(d.doneStops, animate(700*time.Millisecond, fyne.AnimationEaseOut, func(progress float32) {
		d.doneWash.StartColor = withAlpha(doneGray, uint8(float32(doneGray.A)*progress))
		d.doneWash.EndColor = withAlpha(doneDeep, uint8(float32(doneDeep.A)*progress))
		d.doneWash.Refresh()
		// The message appears once the gray covers the countdown.
		d.doneText.Color = withAlpha(white, uint8(235*revealAfter(progress, .5)))
		d.doneText.Refresh()
		if progress >= .5 {
			d.doneSpinner.Show()
		}
	}))
	d.doneSpinner.start()
	d.doneStops = append(d.doneStops, loop(1200*time.Millisecond, func(progress float32) {
		d.doneText.Text = doing + strings.Repeat(".", min(3, int(progress*4)))
		d.doneText.Refresh()
	}))
}

func (d *Desktop) hideDone() {
	if d.doneLayer == nil || !d.doneLayer.Visible() {
		return
	}
	for _, stop := range d.doneStops {
		stop()
	}
	d.doneStops = nil
	d.doneSpinner.halt()
	d.doneSince = time.Time{}
	d.doneLayer.Hide()
}

// resetEffects stops running effects before the views are rebuilt.
func (d *Desktop) resetEffects() {
	if d.stopAfter != nil {
		d.stopAfter()
		d.stopAfter = nil
	}
	if d.slideStop != nil {
		d.slideStop()
		d.slideStop = nil
	}
	if d.spread != nil {
		d.spread.reset()
	}
	d.hideDone()
	d.cancelled = false
}

func (d *Desktop) showError(message string) {
	if d.errorLabel.Text == message {
		return
	}
	d.errorLabel.SetText(message)
	if message == "" {
		d.errorLabel.Hide()
		d.feedback.Show()
	} else {
		d.feedback.Hide()
		d.errorLabel.Show()
	}
	d.window.Content().Refresh()
}

func (d *Desktop) modeSelector() fyne.CanvasObject {
	countdown := newScheduleControl(T("After a delay"), T("After a delay"), true, nil)
	clock := newScheduleControl(T("At a clock time"), T("At a clock time"), true, nil)
	countdown.setSelected(d.mode == timer.ModeDuration, false)
	clock.setSelected(d.mode == timer.ModeClock, false)
	d.refreshEstimate()
	selectMode := func(mode timer.Mode) {
		if d.mode == mode {
			return
		}
		d.mode = mode
		countdown.setSelected(mode == timer.ModeDuration, true)
		clock.setSelected(mode == timer.ModeClock, true)
		if mode == timer.ModeClock {
			d.durationBox.Hide()
			d.clockBox.Show()
		} else {
			d.clockBox.Hide()
			d.durationBox.Show()
		}
		d.showError("")
		d.refreshEstimate()
		d.window.Content().Refresh()
	}
	countdown.OnTapped = func() { selectMode(timer.ModeDuration) }
	clock.OnTapped = func() { selectMode(timer.ModeClock) }
	track := canvas.NewRectangle(current.seg)
	track.CornerRadius = modeTrackRadius
	return container.NewStack(track, inset(container.NewGridWithColumns(2, countdown, clock), modeTrackInset, modeTrackInset))
}

func (d *Desktop) toggleCompact() {
	d.compact = !d.compact
	shown, previous := d.window, d.compactWindow
	if d.compact {
		if d.compactWindow == nil {
			d.buildCompact()
		}
		shown, previous = d.compactWindow, d.window
	}
	if d.engine != nil {
		d.refresh(d.engine.Snapshot())
	}
	if desktopApp, ok := d.app.(desktop.App); ok {
		desktopApp.SetSystemTrayWindow(shown)
	}
	shown.SetCloseIntercept(d.quit)
	showRoundedWindow(shown)
	// The widget starts at the top centre each time, and the full view comes
	// back to its default place in the centre; both can then be dragged.
	// Showing restores the last position, so placing comes after it.
	if d.compact {
		placeWindowTopCenter(shown)
	} else {
		shown.CenterOnScreen()
	}
	shown.RequestFocus()
	if previous != nil {
		previous.Hide()
	}
}

func formatDuration(value time.Duration) string {
	value = max(0, value)
	seconds := int64(value / time.Second)
	if value%time.Second != 0 {
		seconds++
	}
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, (seconds%3600)/60, seconds%60)
}
