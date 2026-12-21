package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/NidusByte-Tech/imperk/internal/timer"
)

const tileWidth, tileHeight = 212, 65

type actionOption struct {
	action timer.Action
	title  string
	detail string
	start  string
	tone   color.Color
	icon   string
}

// actionOptions returns the actions in the active palette, all in one tone
// as the brand is monochrome. Text stays in English; translate it with T
// when displaying.
func actionOptions() []actionOption {
	return []actionOption{
		{timer.ActionShutdown, "Shut down", "Power off this computer", "Schedule shutdown", current.accent, "power"},
		{timer.ActionRestart, "Restart", "Reboot this computer", "Schedule restart", current.accent, "restart"},
		{timer.ActionSleep, "Sleep", "Keep your session open", "Schedule sleep", current.accent, "moon"},
	}
}

func optionFor(action timer.Action) actionOption {
	for _, option := range actionOptions() {
		if option.action == action {
			return option
		}
	}
	return actionOptions()[0]
}

// actionName returns the untranslated title of an action, such as "Shut down".
func actionName(action timer.Action) string {
	for _, option := range actionOptions() {
		if option.action == action {
			return option.title
		}
	}
	return ""
}

func (d *Desktop) actionCards() *fyne.Container {
	options := actionOptions()
	cards := container.New(layout.NewCustomPaddedVBoxLayout(6))
	buttons := make([]*actionTile, len(options))
	selectAction := func(index int) {
		d.action = options[index].action
		d.startButton.SetText(T(options[index].start))
		for i, button := range buttons {
			button.selected = i == index
			button.Refresh()
		}
	}
	initial := 0
	for i, option := range options {
		if option.action == d.action {
			initial = i
		}
		button := &actionTile{option: option}
		button.Text = T(option.title)
		button.OnTapped = func() { selectAction(i) }
		button.ExtendBaseWidget(button)
		buttons[i] = button
		cards.Add(button)
	}
	selectAction(initial)
	return cards
}

// Use Button's activation and keyboard semantics with a card-sized hit area.
type actionTile struct {
	widget.Button
	option   actionOption
	selected bool
	hovered  bool
	focused  bool
}

func (t *actionTile) MouseIn(*desktop.MouseEvent) { t.hovered = true; t.Refresh() }
func (t *actionTile) MouseOut()                   { t.hovered = false; t.Refresh() }
func (t *actionTile) FocusGained()                { t.focused = true; t.Refresh() }
func (t *actionTile) FocusLost()                  { t.focused = false; t.Refresh() }
func (t *actionTile) Cursor() desktop.Cursor      { return desktop.PointerCursor }

func (t *actionTile) TypedKey(event *fyne.KeyEvent) {
	if !t.Disabled() && t.OnTapped != nil && (event.Name == fyne.KeyReturn || event.Name == fyne.KeySpace) {
		t.OnTapped()
	}
}

func (t *actionTile) AccessibilityLabel() string {
	if t.selected {
		return Tf("%s, selected", T(t.option.title))
	}
	return T(t.option.title)
}

func (t *actionTile) CreateRenderer() fyne.WidgetRenderer {
	background := canvas.NewRectangle(color.Transparent)
	background.CornerRadius = radiusTile
	background.StrokeWidth = 1
	background.SetMinSize(fyne.NewSize(tileWidth, tileHeight))
	chip := canvas.NewRectangle(tinted(t.option.tone, 20))
	chip.CornerRadius = 11
	chip.SetMinSize(fyne.NewSquareSize(36))
	icon := iconImage(t.option.icon, t.option.tone, 18)
	badge := container.NewStack(chip, container.NewCenter(icon))
	radio := canvas.NewCircle(color.Transparent)
	radio.StrokeWidth = 1.5
	dot := canvas.NewCircle(t.option.tone)
	radioBox := container.New(&radioLayout{}, radio, dot)
	title := textLine(T(t.option.title), sizeCardTitle, current.ink, true)
	detail := textLine(T(t.option.detail), sizeCaption, current.muted, false)
	labels := container.New(layout.NewCustomPaddedVBoxLayout(1), title, detail)
	stack := container.NewStack(background, container.New(&tileLayout{}, badge, labels, radioBox))
	renderer := &actionTileRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(stack),
		tile:           t, background: background, radio: radio, dot: dot, title: title,
	}
	renderer.Refresh()
	return renderer
}

// tileLayout puts the icon chip at the left, the labels right after it, and
// the radio at the right, all vertically centered, so every tile lines up.
type tileLayout struct{}

func (*tileLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	labels := objects[1].MinSize()
	return fyne.NewSize(10+36+10+labels.Width+10+14+12, max(36, labels.Height))
}

func (*tileLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	centerY := func(height float32) float32 { return (size.Height - height) / 2 }
	objects[0].Resize(fyne.NewSquareSize(36))
	objects[0].Move(fyne.NewPos(10, centerY(36)))
	labels := objects[1].MinSize()
	objects[1].Resize(fyne.NewSize(size.Width-10-36-10-14-12-8, labels.Height))
	objects[1].Move(fyne.NewPos(10+36+10, centerY(labels.Height)))
	objects[2].Resize(fyne.NewSquareSize(14))
	objects[2].Move(fyne.NewPos(size.Width-12-14, centerY(14)))
}

// radioLayout draws a 14 px ring with an optional 6 px dot.
type radioLayout struct{}

func (*radioLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSquareSize(14) }
func (*radioLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Resize(fyne.NewSquareSize(14))
	objects[0].Move(fyne.NewPos((size.Width-14)/2, (size.Height-14)/2))
	objects[1].Resize(fyne.NewSquareSize(6))
	objects[1].Move(fyne.NewPos((size.Width-6)/2, (size.Height-6)/2))
}

type actionTileRenderer struct {
	fyne.WidgetRenderer
	tile       *actionTile
	background *canvas.Rectangle
	radio      *canvas.Circle
	dot        *canvas.Circle
	title      *canvas.Text
}

func (r *actionTileRenderer) Refresh() {
	tone := r.tile.option.tone
	r.background.FillColor = color.Transparent
	r.background.StrokeColor = color.Transparent
	r.radio.StrokeColor = withAlpha(current.muted, 150)
	r.dot.Hidden = true
	if r.tile.hovered {
		r.background.FillColor = current.hover
	}
	if r.tile.selected {
		r.background.FillColor = tinted(tone, 10)
		r.background.StrokeColor = withAlpha(tone, 140)
		r.radio.StrokeColor = tone
		r.dot.Hidden = false
	}
	if r.tile.focused {
		r.background.StrokeColor = withAlpha(current.ink, 120)
	}
	r.title.Text = T(r.tile.option.title)
	r.background.Refresh()
	r.radio.Refresh()
	r.dot.Refresh()
	r.title.Refresh()
	r.WidgetRenderer.Refresh()
}
