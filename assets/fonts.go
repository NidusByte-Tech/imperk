package assets

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

// The IMPERK typefaces, from Google Fonts: Space Grotesk for the interface
// and Manrope for countdowns and times.

//go:embed fonts/SpaceGrotesk-Medium.ttf
var spaceGroteskMedium []byte

//go:embed fonts/SpaceGrotesk-SemiBold.ttf
var spaceGroteskSemiBold []byte

//go:embed fonts/Manrope-SemiBold.ttf
var manropeSemiBold []byte

var (
	SpaceGroteskMedium   = fyne.NewStaticResource("SpaceGrotesk-Medium.ttf", spaceGroteskMedium)
	SpaceGroteskSemiBold = fyne.NewStaticResource("SpaceGrotesk-SemiBold.ttf", spaceGroteskSemiBold)
	ManropeSemiBold      = fyne.NewStaticResource("Manrope-SemiBold.ttf", manropeSemiBold)
)
