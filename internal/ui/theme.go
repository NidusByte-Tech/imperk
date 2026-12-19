package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"

	"github.com/berksemerci/imperk/assets"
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

// The IMPERK palette. The brand is strictly monochrome: every color in the
// app is one of these four, sometimes translucent. Hierarchy comes from
// contrast, never from hue, gradients, glows, or shadows.
var (
	obsidian = color.NRGBA{R: 13, G: 13, B: 13, A: 255}    // #0D0D0D
	onyx     = color.NRGBA{R: 38, G: 38, B: 38, A: 255}    // #262626
	silver   = color.NRGBA{R: 196, G: 196, B: 196, A: 255} // #C4C4C4
	white    = color.NRGBA{R: 255, G: 255, B: 255, A: 255} // #FFFFFF
)

// Full-window states drawn over either theme: Onyx when a timer is
// canceled, Obsidian while the power action starts. Text on them is white.
var (
	cancelFill = onyx
	doneFill   = obsidian
)

type palette struct {
	variant fyne.ThemeVariant

	ink, muted         color.NRGBA
	panel, panelStroke color.NRGBA // cards
	field, fieldStroke color.NRGBA // time input boxes
	hover              color.NRGBA // ghost button and hover wash
	seg, segOn         color.NRGBA // segmented control track and thumb
	accent             color.NRGBA // primary buttons, the ring, the switch
	onAccent           color.NRGBA // text and icons on the accent
	danger             color.NRGBA // errors and the stop button
	warnText           color.NRGBA // the final seconds and failed checks
	track              color.NRGBA
	background         color.NRGBA // the window backdrop
	popup              color.NRGBA // opaque surface for popups
}

var (
	// darkPalette is the negative brand: white on Obsidian, Onyx cards.
	darkPalette = palette{
		variant:     theme.VariantDark,
		ink:         white,
		muted:       silver,
		panel:       onyx,
		panelStroke: withAlpha(white, 16),
		field:       obsidian,
		fieldStroke: withAlpha(white, 26),
		hover:       withAlpha(white, 16),
		seg:         obsidian,
		segOn:       withAlpha(white, 30),
		accent:      white,
		onAccent:    obsidian,
		danger:      white,
		warnText:    white,
		track:       withAlpha(white, 26),
		background:  obsidian,
		popup:       onyx,
	}
	// lightPalette is the positive brand: Obsidian on white, Silver lines.
	lightPalette = palette{
		variant:     theme.VariantLight,
		ink:         obsidian,
		muted:       withAlpha(onyx, 184),
		panel:       white,
		panelStroke: withAlpha(silver, 170),
		field:       white,
		fieldStroke: silver,
		hover:       withAlpha(obsidian, 12),
		seg:         withAlpha(obsidian, 13),
		segOn:       white,
		accent:      obsidian,
		onAccent:    white,
		danger:      obsidian,
		warnText:    obsidian,
		track:       withAlpha(obsidian, 22),
		background:  color.NRGBA{R: 244, G: 244, B: 244, A: 255}, // white with a Silver wash
		popup:       white,
	}
)

// The active colors. They only change on the Fyne main thread, together with
// a rebuild of every open view.
var (
	current                           palette
	ink, muted, surface, line, accent color.NRGBA
)

func init() { applyPalette(themeLight) }

// applyPalette switches the active colors to the dark or light palette.
func applyPalette(name string) {
	current = lightPalette
	if name == themeDark {
		current = darkPalette
	}
	ink, muted, surface, line = current.ink, current.muted, current.panel, current.panelStroke
	accent = current.accent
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
		return assets.ManropeSemiBold
	case style.Italic || style.Symbol:
		return t.Theme.Font(style)
	case style.Bold:
		return assets.SpaceGroteskSemiBold
	default:
		return assets.SpaceGroteskMedium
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

// brandMark is the IMPERK emblem in a color, as a square image.
func brandMark(size float32, shade color.Color) *canvas.Image {
	resource := assets.Emblem(shade)
	if size < 28 { // the brand's minimum for the full emblem
		resource = assets.MicroIcon(shade)
	}
	mark := canvas.NewImageFromResource(resource)
	mark.FillMode = canvas.ImageFillContain
	mark.SetMinSize(fyne.NewSquareSize(size))
	return mark
}

// brandWordmark is the IMPERK lettering at a height, in a color.
func brandWordmark(height float32, shade color.Color) *canvas.Image {
	mark := canvas.NewImageFromResource(assets.Wordmark(shade))
	mark.FillMode = canvas.ImageFillContain
	mark.SetMinSize(fyne.NewSize(height*732/130, height)) // the wordmark's aspect ratio
	return mark
}

// brandLockup is the horizontal logo: the emblem beside the wordmark.
func brandLockup(height float32, shade color.Color) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedHBoxLayout(height*.45),
		container.NewCenter(brandMark(height*1.55, shade)), container.NewCenter(brandWordmark(height*.62, shade)))
}

// glassPanel is a flat card with a hairline border.
func glassPanel(content fyne.CanvasObject, radius, vertical, horizontal float32) *fyne.Container {
	card := canvas.NewRectangle(current.panel)
	card.CornerRadius = radius
	card.StrokeColor = current.panelStroke
	card.StrokeWidth = 1
	return container.NewStack(card, inset(content, vertical, horizontal))
}

// background draws the flat window backdrop.
func background() fyne.CanvasObject {
	return canvas.NewRectangle(current.background)
}

// IMPERK is a NidusByte brand. The attribution and the motto are not
// translated.
const (
	brandAttribution = "BY NIDUSBYTE"
	brandMotto       = "Power. Time. Control."
)

// attributionColor is Silver on dark backgrounds and Onyx on light ones.
func attributionColor() color.NRGBA {
	if current.variant == theme.VariantDark {
		return silver
	}
	return onyx
}
