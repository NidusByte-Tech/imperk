package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/NidusByte-Tech/imperk/assets"
)

const modeTrackRadius, modeTrackInset = 12, 3

type controlKind int

const (
	kindPlain   controlKind = iota // small text glyph button
	kindSegment                    // one choice of a segmented control
	kindToolbar                    // title bar button with icon and label
	kindIcon                       // icon-only title bar button
	kindRound                      // round −/+ stepper button
	kindStop                       // widget stop: red circle with a filled square
	kindChip                       // small filled text button
)

// scheduleControl keeps feedback inside a fixed shape instead of using
// Fyne's expanding button ripple.
type scheduleControl struct {
	widget.Button
	accessibleName string
	kind           controlKind
	isMode         bool // kept for tests: true for segmented choices
	iconName       string
	selected       bool
	hovered        bool
	focused        bool
	emphasis       float32
	stopAnimation  func()
	animating      bool // an emphasis animation is in progress
	// light draws the control in white, for the Onyx and Obsidian overlays.
	light bool
}

func newScheduleControl(label, accessibleName string, isMode bool, action func()) *scheduleControl {
	control := &scheduleControl{accessibleName: accessibleName, isMode: isMode}
	if isMode {
		control.kind = kindSegment
	}
	control.Text, control.OnTapped = label, action
	control.ExtendBaseWidget(control)
	return control
}

func newToolbarControl(label, icon string, action func()) *scheduleControl {
	control := newScheduleControl(label, label, false, action)
	control.kind, control.iconName = kindToolbar, icon
	return control
}

func newIconControl(icon, accessibleName string, action func()) *scheduleControl {
	control := newScheduleControl("", accessibleName, false, action)
	control.kind, control.iconName = kindIcon, icon
	return control
}

func newRoundControl(icon, accessibleName string, action func()) *scheduleControl {
	control := newIconControl(icon, accessibleName, action)
	control.kind = kindRound
	return control
}

func newChipControl(label, accessibleName string, action func()) *scheduleControl {
	control := newScheduleControl(label, accessibleName, false, action)
	control.kind = kindChip
	return control
}

func newStopControl(accessibleName string, action func()) *scheduleControl {
	control := newIconControl("square", accessibleName, action)
	control.kind = kindStop
	return control
}

func (c *scheduleControl) Cursor() desktop.Cursor { return desktop.PointerCursor }
func (c *scheduleControl) MouseIn(*desktop.MouseEvent) {
	c.hovered = true
	c.Refresh()
}
func (c *scheduleControl) MouseOut() {
	c.hovered = false
	c.Refresh()
}
func (c *scheduleControl) FocusGained() {
	c.focused = true
	c.Refresh()
}
func (c *scheduleControl) FocusLost() {
	c.focused = false
	c.Refresh()
}

func (c *scheduleControl) AccessibilityLabel() string {
	if c.selected {
		return Tf("%s, selected", c.accessibleName)
	}
	return c.accessibleName
}

func (c *scheduleControl) TypedKey(event *fyne.KeyEvent) {
	if event.Name == fyne.KeyReturn || event.Name == fyne.KeySpace {
		c.Tapped(nil)
	}
}

func (c *scheduleControl) Tapped(*fyne.PointEvent) {
	if c.Disabled() || c.OnTapped == nil {
		return
	}
	if c.kind != kindSegment && animationsEnabled() {
		c.emphasis = 1
		c.Refresh()
		c.animateTo(0)
	}
	c.OnTapped()
}

func (c *scheduleControl) setSelected(selected, animate bool) {
	if c.selected == selected {
		return
	}
	c.selected = selected
	target := float32(0)
	if selected {
		target = 1
	}
	if animate {
		c.animateTo(target)
	} else {
		c.emphasis = target
	}
	c.Refresh()
}

func (c *scheduleControl) animateTo(target float32) {
	if c.stopAnimation != nil {
		c.stopAnimation()
		c.stopAnimation = nil
	}
	start := c.emphasis
	if start == target {
		c.Refresh()
		return
	}
	c.animating = true
	c.stopAnimation = animate(140*time.Millisecond, fyne.AnimationEaseOut, func(progress float32) {
		c.emphasis = start + (target-start)*progress
		c.Refresh()
		if progress >= 1 {
			c.animating = false
		}
	})
}

func (c *scheduleControl) CreateRenderer() fyne.WidgetRenderer {
	back := canvas.NewRectangle(color.Transparent)
	back.StrokeWidth = 1
	label := textLine(c.Text, sizeBody, current.muted, true)
	var face fyne.CanvasObject = label
	var icon *canvas.Image
	switch c.kind {
	case kindSegment:
		back.CornerRadius = modeTrackRadius - modeTrackInset
		back.SetMinSize(fyne.NewSize(96, 28))
	case kindToolbar:
		back.CornerRadius = 9
		back.SetMinSize(fyne.NewSize(28, 28))
		label.TextStyle.Bold = false
		icon = iconImage(c.iconName, current.muted, 15)
		face = inset(container.New(layout.NewCustomPaddedHBoxLayout(6), container.NewCenter(icon), container.NewCenter(label)), 0, 9)
	case kindIcon:
		back.CornerRadius = 9
		back.SetMinSize(fyne.NewSize(28, 28))
		icon = iconImage(c.iconName, current.muted, 15)
		face = icon
	case kindRound:
		back.CornerRadius = 11
		back.SetMinSize(fyne.NewSquareSize(22))
		icon = iconImage(c.iconName, current.muted, 12)
		face = icon
	case kindStop:
		back.CornerRadius = 12
		back.SetMinSize(fyne.NewSquareSize(24))
		icon = iconImage(c.iconName, current.danger, 10)
		face = icon
	case kindChip:
		back.CornerRadius = 9
		back.SetMinSize(fyne.NewSize(0, 26))
		label.TextSize = sizeCaption
		face = inset(label, 0, 7)
	default:
		back.CornerRadius = 8
		back.SetMinSize(fyne.NewSize(25, 28))
		label.TextSize = 16
	}
	content := container.NewStack(back, container.NewCenter(face))
	renderer := &scheduleControlRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(content), control: c, back: back, label: label, icon: icon,
	}
	renderer.Refresh()
	return renderer
}

type scheduleControlRenderer struct {
	fyne.WidgetRenderer
	control *scheduleControl
	back    *canvas.Rectangle
	label   *canvas.Text
	icon    *canvas.Image
}

func (r *scheduleControlRenderer) Refresh() {
	c := r.control
	r.back.FillColor = color.Transparent
	r.back.StrokeColor = color.Transparent
	r.label.Text = c.Text
	foreground := current.muted
	switch c.kind {
	case kindSegment:
		if c.emphasis > 0 {
			r.back.FillColor = mixColor(withAlpha(current.segOn, 0), current.segOn, c.emphasis)
		}
		if c.selected {
			foreground = current.ink
		}
	case kindRound, kindChip:
		r.back.FillColor = current.hover
		if c.hovered {
			foreground = current.ink
			r.back.FillColor = withAlpha(current.ink, 28)
		}
	case kindStop:
		r.back.FillColor = withAlpha(current.danger, 41)
		if c.hovered {
			r.back.FillColor = withAlpha(current.danger, 72)
		}
	default:
		if c.hovered {
			r.back.FillColor = current.hover
			foreground = current.ink
		}
		if c.emphasis > 0 && c.kind != kindSegment {
			r.back.FillColor = withAlpha(current.accent, uint8(60*c.emphasis))
		}
	}
	if c.focused {
		r.back.StrokeColor = withAlpha(current.accent, 160)
		if c.kind != kindSegment {
			foreground = current.ink
		}
	}
	if c.light {
		foreground = white
		if c.kind == kindStop {
			r.back.FillColor = withAlpha(white, 46)
		}
	}
	r.label.Color = foreground
	if r.icon != nil {
		iconColor := foreground
		if c.kind == kindStop && !c.light {
			iconColor = current.danger
		}
		r.icon.Resource = assets.Icon(c.iconName, iconColor)
		r.icon.Refresh()
	}
	r.back.Refresh()
	r.label.Refresh()
}

// segmented draws a row of mutually exclusive choices: a quiet track with a
// raised thumb behind the selected choice.
func segmented(options []string, selected int, choose func(int)) fyne.CanvasObject {
	controls := make([]*scheduleControl, len(options))
	row := container.NewGridWithColumns(len(options))
	for i, option := range options {
		control := newScheduleControl(option, option, true, nil)
		control.setSelected(i == selected, false)
		control.OnTapped = func() {
			if controls[i].selected {
				return
			}
			for j, other := range controls {
				other.setSelected(j == i, true)
			}
			choose(i)
		}
		controls[i] = control
		row.Add(control)
	}
	track := canvas.NewRectangle(current.seg)
	track.CornerRadius = modeTrackRadius
	return container.NewStack(track, inset(row, modeTrackInset, modeTrackInset))
}
