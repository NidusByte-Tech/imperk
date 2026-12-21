//go:build screenshots

// Renders the README screenshots and animations with Fyne's test driver and
// writes the finished images to docs/screenshots:
//
//	go test -tags screenshots -run TestScreenshots ./internal/ui
//
// Raw captures go to $IMPERK_SHOTS (default: a imperk-shots folder in
// the system temp directory).
package ui

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/NidusByte-Tech/imperk/internal/timer"
	"github.com/NidusByte-Tech/imperk/packaging"
)

const (
	stillScale = 2
	frameScale = 1.5
	frameRate  = 20
)

// virtualMotion replaces the animation loop with a clock the test advances.
type virtualMotion struct {
	now    time.Duration
	anims  []*virtualAnimation
	timers []*virtualTimer
}

type virtualAnimation struct {
	start, duration time.Duration
	curve           fyne.AnimationCurve
	repeat, stopped bool
	tick            func(float32)
}

type virtualTimer struct {
	due      time.Duration
	fn       func()
	canceled bool
}

func (m *virtualMotion) animate(duration time.Duration, curve fyne.AnimationCurve, repeat bool, tick func(float32)) func() {
	a := &virtualAnimation{start: m.now, duration: duration, curve: curve, repeat: repeat, tick: tick}
	m.anims = append(m.anims, a)
	tick(curve(0))
	return func() { a.stopped = true }
}

func (m *virtualMotion) after(delay time.Duration, fn func()) func() {
	t := &virtualTimer{due: m.now + delay, fn: fn}
	m.timers = append(m.timers, t)
	return func() { t.canceled = true }
}

// advance moves the clock, firing timers in order and ticking animations.
func (m *virtualMotion) advance(step time.Duration) {
	target := m.now + step
	for {
		sort.SliceStable(m.timers, func(i, j int) bool { return m.timers[i].due < m.timers[j].due })
		if len(m.timers) == 0 || m.timers[0].due > target {
			break
		}
		next := m.timers[0]
		m.timers = m.timers[1:]
		m.tickTo(next.due)
		if !next.canceled {
			next.fn()
		}
	}
	m.tickTo(target)
}

func (m *virtualMotion) tickTo(now time.Duration) {
	m.now = now
	for _, a := range m.anims {
		if a.stopped {
			continue
		}
		progress := float32(now-a.start) / float32(a.duration)
		if a.repeat {
			progress -= float32(int(progress))
		} else if progress >= 1 {
			progress, a.stopped = 1, true
		}
		a.tick(a.curve(progress))
	}
}

type shotScheduler struct{}

func (shotScheduler) Schedule(time.Time, func()) (timer.Cancellation, error) {
	return shotCancel{}, nil
}
func (shotScheduler) Shutdown() {}

type shotCancel struct{}

func (shotCancel) Cancel() {}

type shotClock struct{ now time.Time }

func (c *shotClock) Now() time.Time { return c.now }

type shooter struct {
	t   *testing.T
	dir string
}

func (s *shooter) save(window fyne.Window, width, height float32, scale float32, path string) {
	window.Resize(fyne.NewSize(width, height))
	window.Canvas().(test.WindowlessCanvas).SetScale(scale)
	window.Content().Refresh()
	full := filepath.Join(s.dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		s.t.Fatal(err)
	}
	f, err := os.Create(full)
	if err != nil {
		s.t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, window.Canvas().Capture()); err != nil {
		s.t.Fatal(err)
	}
}

// still saves one capture at README resolution.
func (s *shooter) still(window fyne.Window, width, height float32, name string) {
	s.save(window, width, height, stillScale, name+".png")
}

// recorder captures numbered frames while advancing the virtual clock.
type recorder struct {
	s      *shooter
	m      *virtualMotion
	window fyne.Window
	size   fyne.Size
	name   string
	frame  int
}

func (r *recorder) hold(duration time.Duration, each func(elapsed time.Duration)) {
	step := time.Second / frameRate
	for elapsed := time.Duration(0); elapsed < duration; elapsed += step {
		if each != nil {
			each(elapsed)
		}
		r.frame++
		r.s.save(r.window, r.size.Width, r.size.Height, frameScale, fmt.Sprintf("%s/%04d.png", r.name, r.frame))
		r.m.advance(step)
	}
}

type scene struct {
	app    fyne.App
	d      *Desktop
	engine *timer.Engine
	clock  *shotClock
	motion *virtualMotion
}

func newScene(t *testing.T, theme, lang string) *scene {
	t.Helper()
	motion := &virtualMotion{}
	motionDriver = motion
	animationsEnabled = func() bool { return true }
	app := test.NewApp()
	app.Preferences().SetString(preferenceTheme, theme)
	app.Preferences().SetString(preferenceLanguage, lang)
	app.Preferences().SetString(preferenceTimeFormat, timeFormat24)
	clock := &shotClock{now: time.Date(2026, time.December, 1, 20, 30, 0, 0, time.Local)}
	engine := timer.NewEngine(clock, shotScheduler{}, nil)
	d := New(app, engine)
	d.services.Version = packaging.Version()
	d.services.StartsAtLogin = func() bool { return true }
	d.services.SetStartAtLogin = func(bool) error { return nil }
	return &scene{app: app, d: d, engine: engine, clock: clock, motion: motion}
}

func (sc *scene) close() {
	sc.app.Quit()
	motionDriver = fyneMotion{}
	animationsEnabled = func() bool { return false }
}

// tickEngine moves the fake clock and shows the engine's state.
func (sc *scene) tickEngine(step time.Duration) {
	sc.clock.now = sc.clock.now.Add(step)
	sc.d.refresh(sc.engine.Snapshot())
}

func (sc *scene) setDelay(h, m, s int) {
	sc.d.hours.setValue(h)
	sc.d.minutes.setValue(m)
	sc.d.seconds.setValue(s)
}

func (sc *scene) selectAction(action timer.Action) {
	walkContents(sc.d.window.Content(), func(o fyne.CanvasObject) {
		if tile, ok := o.(*actionTile); ok && tile.option.action == action {
			test.Tap(tile)
		}
	})
}

func (sc *scene) tapMode(label string) {
	walkContents(sc.d.window.Content(), func(o fyne.CanvasObject) {
		if c, ok := o.(*scheduleControl); ok && c.kind == kindSegment && c.Text == label {
			test.Tap(c)
		}
	})
}

func TestScreenshots(t *testing.T) {
	dir := os.Getenv("IMPERK_SHOTS")
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "imperk-shots")
	}
	_ = os.RemoveAll(dir)
	s := &shooter{t: t, dir: dir}
	defer func() { language = languageEnglish; applyPalette(themeLight); clock12 = false }()

	// Light theme stills.
	sc := newScene(t, themeLight, languageEnglish)
	d := sc.d
	settle := func() { sc.motion.advance(2 * time.Second) }
	s.still(d.window, fullWidth, fullHeight, "light-main")
	sc.tapMode("At a clock time")
	settle()
	s.still(d.window, fullWidth, fullHeight, "light-clock")
	sc.tapMode("After a delay")
	settle()
	if _, err := sc.engine.Start(context.Background(), d.scheduleRequest()); err != nil {
		t.Fatal(err)
	}
	sc.tickEngine(31*time.Minute + 48*time.Second)
	settle()
	s.still(d.window, fullWidth, fullHeight, "light-running")
	d.buildCompact()
	sc.tickEngine(0)
	s.still(d.compactWindow, compactWidth, compactHeight, "light-widget")
	sc.engine.Cancel()
	sc.tickEngine(0)
	settle()
	d.showSettings()
	settle()
	s.still(d.settingsWindow, settingsWidth, d.settingsWindow.Content().MinSize().Height, "light-settings")
	d.showAbout()
	s.still(d.aboutWindow, aboutWidth, aboutHeight, "light-about")
	sc.close()

	// Final seconds and finish, main window: last 12 seconds, then gray.
	sc = newScene(t, themeLight, languageEnglish)
	d = sc.d
	sc.setDelay(0, 0, 12)
	settle = func() { sc.motion.advance(2 * time.Second) }
	test.Tap(d.startButton)
	settle()
	sc.clock.now = sc.clock.now.Add(-2 * time.Second) // undo the settle time
	r := &recorder{s: s, m: sc.motion, window: d.window, size: fyne.NewSize(fullWidth, fullHeight), name: "anim-finish"}
	r.hold(12*time.Second+200*time.Millisecond, func(elapsed time.Duration) {
		sc.clock.now = sc.clock.now.Add(time.Second / frameRate)
		snapshot := sc.engine.Snapshot()
		if snapshot.Remaining <= 0 && snapshot.Phase != timer.PhaseComplete {
			snapshot.Phase, snapshot.Remaining = timer.PhaseComplete, 0
		}
		d.refresh(snapshot)
	})
	r.hold(2200*time.Millisecond, nil)
	s.still(d.window, fullWidth, fullHeight, "light-done")
	sc.close()

	// Warning stills.
	sc = newScene(t, themeLight, languageEnglish)
	d = sc.d
	sc.setDelay(0, 1, 0)
	test.Tap(d.startButton)
	sc.motion.advance(time.Second)
	sc.tickEngine(53 * time.Second)
	sc.motion.advance(time.Second)
	s.still(d.window, fullWidth, fullHeight, "light-warning")
	sc.close()

	// Start and cancel, main window.
	sc = newScene(t, themeLight, languageEnglish)
	d = sc.d
	sc.selectAction(timer.ActionRestart)
	r = &recorder{s: s, m: sc.motion, window: d.window, size: fyne.NewSize(fullWidth, fullHeight), name: "anim-start-cancel"}
	r.hold(900*time.Millisecond, nil)
	test.Tap(d.startButton)
	r.hold(1800*time.Millisecond, func(time.Duration) { sc.tickEngine(time.Second / frameRate) })
	test.Tap(d.cancel)
	r.hold(900*time.Millisecond, nil)
	s.still(d.window, fullWidth, fullHeight, "light-cancelled")
	r.hold(2200*time.Millisecond, nil)
	sc.close()

	// Widget: final seconds and finish.
	sc = newScene(t, themeDark, languageEnglish)
	d = sc.d
	sc.setDelay(0, 0, 12)
	test.Tap(d.startButton)
	d.toggleCompact()
	r = &recorder{s: s, m: sc.motion, window: d.compactWindow, size: fyne.NewSize(compactWidth, compactHeight), name: "anim-widget-finish"}
	shotStates := map[int]string{7: "dark-widget-warning", 2: "dark-widget-critical"}
	r.hold(12*time.Second+200*time.Millisecond, func(elapsed time.Duration) {
		sc.clock.now = sc.clock.now.Add(time.Second / frameRate)
		snapshot := sc.engine.Snapshot()
		if snapshot.Remaining <= 0 {
			snapshot.Phase, snapshot.Remaining = timer.PhaseComplete, 0
		}
		d.refresh(snapshot)
		// Capture a still mid-sweep for each warning color.
		view := d.widgetView
		if name, ok := shotStates[secondsLeft(snapshot)]; ok && view.sweep.Visible() && view.sweepAt.progress > .55 {
			s.still(d.compactWindow, compactWidth, compactHeight, name)
			delete(shotStates, secondsLeft(snapshot))
		}
	})
	r.hold(1800*time.Millisecond, nil)
	s.still(d.compactWindow, compactWidth, compactHeight, "dark-widget-done")
	sc.close()

	// Widget: cancel.
	sc = newScene(t, themeDark, languageEnglish)
	d = sc.d
	sc.selectAction(timer.ActionSleep)
	test.Tap(d.startButton)
	d.toggleCompact()
	sc.tickEngine(22*time.Minute + 5*time.Second)
	s.still(d.compactWindow, compactWidth, compactHeight, "dark-widget")
	r = &recorder{s: s, m: sc.motion, window: d.compactWindow, size: fyne.NewSize(compactWidth, compactHeight), name: "anim-widget-cancel"}
	r.hold(800*time.Millisecond, nil)
	test.Tap(d.widgetView.cancel)
	r.hold(1500*time.Millisecond, nil)
	s.still(d.compactWindow, compactWidth, compactHeight, "dark-widget-cancelled")
	r.hold(2000*time.Millisecond, nil)
	sc.close()

	// Dark theme stills.
	sc = newScene(t, themeDark, languageEnglish)
	d = sc.d
	s.still(d.window, fullWidth, fullHeight, "dark-main")
	sc.setDelay(0, 45, 0)
	sc.selectAction(timer.ActionSleep)
	test.Tap(d.startButton)
	sc.tickEngine(12*time.Minute + 23*time.Second)
	sc.motion.advance(2 * time.Second)
	s.still(d.window, fullWidth, fullHeight, "dark-running")
	sc.engine.Cancel()
	sc.tickEngine(0)
	d.showSettings()
	sc.motion.advance(time.Second)
	s.still(d.settingsWindow, settingsWidth, d.settingsWindow.Content().MinSize().Height, "dark-settings")
	sc.close()

	// A repeating schedule.
	sc = newScene(t, themeLight, languageEnglish)
	sc.tapMode("At a clock time")
	sc.tapMode("Every day")
	sc.motion.advance(time.Second)
	test.Tap(sc.d.startButton)
	sc.tickEngine(40 * time.Minute)
	sc.motion.advance(2 * time.Second)
	s.still(sc.d.window, fullWidth, fullHeight, "light-repeat")
	sc.close()

	// Turkish, and the 12-hour clock.
	sc = newScene(t, themeLight, languageTurkish)
	s.still(sc.d.window, fullWidth, fullHeight, "light-main-tr")
	sc.close()
	sc = newScene(t, themeDark, languageEnglish)
	sc.d.changeSettings(func(s *Settings) { s.TimeFormat = timeFormat12 })
	sc.tapMode("At a clock time")
	sc.motion.advance(time.Second)
	s.still(sc.d.window, fullWidth, fullHeight, "dark-clock-12h")
	sc.close()

	t.Logf("captures written to %s", dir)
	if err := composeReadmeImages(dir, filepath.Join("..", "..", "docs", "screenshots")); err != nil {
		t.Fatal(err)
	}
}
