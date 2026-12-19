package assets

import (
	_ "embed"
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// The IMPERK marks come from the brand asset pack. The SVGs are drawn in
// Obsidian (#0D0D0D) and recolored for the active theme.

//go:embed brand/app-icon.png
var appIcon []byte

//go:embed brand/emblem.svg
var emblem string

//go:embed brand/micro-icon.svg
var microIcon string

//go:embed brand/wordmark.svg
var wordmark string

// AppIcon is the app icon: the emblem on an Obsidian tile.
var AppIcon = fyne.NewStaticResource("imperk.png", appIcon)

const obsidian = "#0D0D0D"

// Emblem is the standalone mark, for sizes from 28 px.
func Emblem(shade color.Color) fyne.Resource { return recolor("imperk-emblem", emblem, shade) }

// MicroIcon is the thickened mark for 16–24 px, such as the system tray.
func MicroIcon(shade color.Color) fyne.Resource {
	return recolor("imperk-micro-icon", microIcon, shade)
}

// TemplateMicroIcon is the tray mark that macOS tints to match the menu bar.
func TemplateMicroIcon() fyne.Resource {
	return theme.NewThemedResource(fyne.NewStaticResource("imperk-micro-icon.svg", []byte(microIcon)))
}

// Wordmark is the IMPERK lettering.
func Wordmark(shade color.Color) fyne.Resource { return recolor("imperk-wordmark", wordmark, shade) }

func recolor(name, svg string, shade color.Color) fyne.Resource {
	r, g, b, _ := shade.RGBA()
	hex := fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, b>>8)
	return fyne.NewStaticResource(fmt.Sprintf("%s-%s.svg", name, hex[1:]), []byte(strings.ReplaceAll(svg, obsidian, hex)))
}
