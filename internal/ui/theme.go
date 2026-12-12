package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"

	"github.com/berksemerci/pc-closer/assets"
)

const (
	sizeCaption     float32 = 11
	sizeBody        float32 = 13
	sizeCardTitle   float32 = 14
	sizeSection     float32 = 20
	sizeNumeric     float32 = 19
	sizeCountdown   float32 = 27
	sizeWidgetClock float32 = 17
	sizeWidgetText  float32 = 11.5

	radiusPanel  float32 = 20
	radiusTile   float32 = 16
	radiusButton float32 = 12
	radiusField  float32 = 10
)

const (
	themeDark  = "dark"
	themeLight = "light"
)

// Fixed warning colors shared by the ring and the widget.
var (
	warnYellow = color.NRGBA{R: 250, G: 204, B: 21, A: 255}
	ringRed    = color.NRGBA{R: 225, G: 29, B: 72, A: 255}
	cancelRed  = color.NRGBA{R: 225, G: 29, B: 72, A: 235}
	cancelDeep = color.NRGBA{R: 136, G: 19, B: 55, A: 242}
	doneGray   = color.NRGBA{R: 71, G: 78, B: 88, A: 255}
	doneDeep   = color.NRGBA{R: 38, G: 42, B: 49, A: 255}
	white      = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
)

type palette struct {
	variant fyne.ThemeVariant

	ink, muted           color.NRGBA
	panel, panelStroke   color.NRGBA // translucent "glass" cards
	field, fieldStroke   color.NRGBA // time input boxes
	hover                color.NRGBA // ghost button and hover wash
	seg, segOn           color.NRGBA // segmented control track and thumb
	accent, accentEnd    color.NRGBA // primary gradient
	onAccent             color.NRGBA
	violet, amber        color.NRGBA // restart and sleep tones
	danger               color.NRGBA
	warnText             color.NRGBA // readable yellow text
	track                color.NRGBA
	bgStart, bgEnd       color.NRGBA
	glowA, glowB         color.NRGBA
	shadow, buttonShadow color.NRGBA
	popup                color.NRGBA // opaque surface for popups
}

var (
	darkPalette = palette{
		variant:      theme.VariantDark,
		ink:          color.NRGBA{R: 238, G: 243, B: 246, A: 255},
		muted:        color.NRGBA{R: 147, G: 163, B: 174, A: 255},
		panel:        color.NRGBA{R: 255, G: 255, B: 255, A: 13},
		panelStroke:  color.NRGBA{R: 255, G: 255, B: 255, A: 26},
		field:        color.NRGBA{R: 0, G: 0, B: 0, A: 71},
		fieldStroke:  color.NRGBA{R: 255, G: 255, B: 255, A: 18},
		hover:        color.NRGBA{R: 255, G: 255, B: 255, A: 18},
		seg:          color.NRGBA{R: 0, G: 0, B: 0, A: 71},
		segOn:        color.NRGBA{R: 255, G: 255, B: 255, A: 28},
		accent:       color.NRGBA{R: 94, G: 234, B: 212, A: 255},
		accentEnd:    color.NRGBA{R: 96, G: 165, B: 250, A: 255},
		onAccent:     color.NRGBA{R: 6, G: 32, B: 29, A: 255},
		violet:       color.NRGBA{R: 167, G: 139, B: 250, A: 255},
		amber:        color.NRGBA{R: 251, G: 191, B: 36, A: 255},
		danger:       color.NRGBA{R: 251, G: 113, B: 133, A: 255},
		warnText:     warnYellow,
		track:        color.NRGBA{R: 255, G: 255, B: 255, A: 20},
		bgStart:      color.NRGBA{R: 10, G: 17, B: 32, A: 255},
		bgEnd:        color.NRGBA{R: 12, G: 29, B: 34, A: 255},
		glowA:        color.NRGBA{R: 45, G: 212, B: 191, A: 72},
		glowB:        color.NRGBA{R: 139, G: 92, B: 246, A: 61},
		shadow:       color.NRGBA{R: 0, G: 0, B: 0, A: 90},
		buttonShadow: color.NRGBA{R: 94, G: 234, B: 212, A: 72},
		popup:        color.NRGBA{R: 17, G: 27, B: 38, A: 255},
	}
	lightPalette = palette{
		variant:      theme.VariantLight,
		ink:          color.NRGBA{R: 15, G: 23, B: 42, A: 255},
		muted:        color.NRGBA{R: 91, G: 107, B: 122, A: 255},
		panel:        color.NRGBA{R: 255, G: 255, B: 255, A: 168},
		panelStroke:  color.NRGBA{R: 255, G: 255, B: 255, A: 242},
		field:        color.NRGBA{R: 255, G: 255, B: 255, A: 217},
		fieldStroke:  color.NRGBA{R: 15, G: 23, B: 42, A: 20},
		hover:        color.NRGBA{R: 15, G: 23, B: 42, A: 13},
		seg:          color.NRGBA{R: 15, G: 23, B: 42, A: 13},
		segOn:        color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		accent:       color.NRGBA{R: 13, G: 148, B: 136, A: 255},
		accentEnd:    color.NRGBA{R: 37, G: 99, B: 235, A: 255},
		onAccent:     color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		violet:       color.NRGBA{R: 124, G: 58, B: 237, A: 255},
		amber:        color.NRGBA{R: 217, G: 119, B: 6, A: 255},
		danger:       color.NRGBA{R: 225, G: 29, B: 72, A: 255},
		warnText:     color.NRGBA{R: 161, G: 98, B: 7, A: 255},
		track:        color.NRGBA{R: 15, G: 23, B: 42, A: 20},
		bgStart:      color.NRGBA{R: 243, G: 246, B: 251, A: 255},
		bgEnd:        color.NRGBA{R: 230, G: 240, B: 242, A: 255},
		glowA:        color.NRGBA{R: 20, G: 184, B: 166, A: 56},
		glowB:        color.NRGBA{R: 139, G: 92, B: 246, A: 41},
		shadow:       color.NRGBA{R: 15, G: 23, B: 42, A: 26},
		buttonShadow: color.NRGBA{R: 37, G: 99, B: 235, A: 64},
		popup:        color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	}
)

// The active colors. They only change on the Fyne main thread, together with
// a rebuild of every open view.
var (
	current                                          palette
	ink, muted, surface, line, accent, amber, violet color.NRGBA
)

func init() { applyPalette(themeLight) }

// applyPalette switches the active colors to the dark or light palette.
func applyPalette(name string) {
	current = lightPalette
	if name == themeDark {
		current = darkPalette
	}
	ink, muted, surface, line = current.ink, current.muted, current.panel, current.panelStroke
	accent, amber, violet = current.accent, current.amber, current.violet
}

type desktopTheme struct{ fyne.Theme }

func Theme() fyne.Theme { return desktopTheme{theme.DefaultTheme()} }

func (t desktopTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return current.popup
	case theme.ColorNameForeground:
		return current.ink
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		return current.muted
	case theme.ColorNameButton:
		return current.hover
	case theme.ColorNameInputBackground:
		return current.field
	case theme.ColorNameInputBorder:
		return current.fieldStroke
	case theme.ColorNameForegroundOnPrimary:
		return current.onAccent
	case theme.ColorNamePrimary, theme.ColorNameFocus, theme.ColorNameHyperlink:
		return current.accent
	case theme.ColorNameWarning:
		return current.warnText
	case theme.ColorNameError:
		return current.danger
	case theme.ColorNameHover:
		return current.hover
	default:
		return t.Theme.Color(name, current.variant)
	}
}

func (t desktopTheme) Font(style fyne.TextStyle) fyne.Resource {
	switch {
	case style.Monospace:
		return assets.GeistMono
	case style.Italic || style.Symbol:
		return t.Theme.Font(style)
	case style.Bold:
		return assets.AlloSemibold
	default:
		return assets.AlloRegular
	}
}

func (t desktopTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return sizeBody
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return radiusField
	case theme.SizeNamePadding:
		return 6
	default:
		return t.Theme.Size(name)
	}
}

// withAlpha returns the color with a new alpha (0–255).
func withAlpha(shade color.Color, alpha uint8) color.NRGBA {
	c := color.NRGBAModel.Convert(shade).(color.NRGBA)
	c.A = alpha
	return c
}

// tinted returns a translucent wash of a tone, used for selected cards and
// icon chips. Strength is 0–255.
func tinted(tone color.Color, strength uint16) color.Color {
	return withAlpha(tone, uint8(min(255, strength)))
}

func inset(content fyne.CanvasObject, vertical, horizontal float32) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(vertical, vertical, horizontal, horizontal), content)
}

func textLine(value string, size float32, shade color.Color, bold bool) *canvas.Text {
	text := canvas.NewText(value, shade)
	text.TextSize = size
	text.TextStyle.Bold = bold
	return text
}

func brandLogo(size float32) *canvas.Image {
	logo := canvas.NewImageFromResource(assets.AppIcon)
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSquareSize(size))
	return logo
}

// glassPanel is a translucent card with a hairline border and a soft shadow.
func glassPanel(content fyne.CanvasObject, radius, vertical, horizontal float32) *fyne.Container {
	card := canvas.NewRectangle(current.panel)
	card.CornerRadius = radius
	card.StrokeColor = current.panelStroke
	card.StrokeWidth = 1
	card.Shadow = canvas.Shadow{Color: current.shadow, BlurRadius: 22, Offset: fyne.NewPos(0, 8), Variant: canvas.DropShadow}
	return container.NewStack(card, inset(content, vertical, horizontal))
}

// background draws the window backdrop: a diagonal gradient with two soft
// colored glows in opposite corners.
func background() fyne.CanvasObject {
	base := canvas.NewLinearGradient(current.bgStart, current.bgEnd, 315)
	glowA := canvas.NewRadialGradient(current.glowA, withAlpha(current.glowA, 0))
	glowB := canvas.NewRadialGradient(current.glowB, withAlpha(current.glowB, 0))
	return container.NewStack(base, container.New(&glowLayout{}, glowA, glowB))
}

// glowLayout places the first glow above the top-left corner and the second
// below the bottom-right corner, so only their soft edges show.
type glowLayout struct{}

func (*glowLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (*glowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	const diameter = 420
	objects[0].Resize(fyne.NewSquareSize(diameter))
	objects[0].Move(fyne.NewPos(-160, -220))
	objects[1].Resize(fyne.NewSquareSize(diameter))
	objects[1].Move(fyne.NewPos(size.Width-diameter+170, size.Height-diameter+240))
}
