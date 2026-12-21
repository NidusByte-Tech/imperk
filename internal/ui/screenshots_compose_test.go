//go:build screenshots

package ui

// Composes the README images from the raw captures: stills get rounded
// corners and a soft shadow on a transparent background, so they sit well on
// GitHub's light and dark pages, and frame folders become GIFs.

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

const (
	cornerRadius = 8 // window corner radius in points; Windows 11 uses 8
	frameDelayMS = 1000 / frameRate
	lastFrameMS  = 1200 // pause on the last frame before a GIF loops
)

// frameColor outlines each window: Silver, as the brand has no shadows.
var frameColor = silver

func composeReadmeImages(raw, out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(out, "*"))
	for _, path := range old {
		os.Remove(path)
	}
	stills := []string{
		"light-main", "light-clock", "light-repeat", "light-running", "light-warning", "light-cancelled", "light-done",
		"light-settings", "light-about", "light-main-tr", "dark-main", "dark-running", "dark-settings",
		"dark-clock-12h", "light-widget", "dark-widget", "dark-widget-warning", "dark-widget-critical",
		"dark-widget-cancelled", "dark-widget-done",
	}
	for _, name := range stills {
		window, err := loadPNG(filepath.Join(raw, name+".png"))
		if err != nil {
			return err
		}
		if err := savePNG(filepath.Join(out, name+".png"), withFrame(rounded(window, cornerRadius*stillScale), stillScale)); err != nil {
			return err
		}
	}
	if err := composeHero(raw, out); err != nil {
		return err
	}
	for _, g := range []struct {
		name         string
		width, every int
	}{
		{"anim-start-cancel", 700, 1},
		{"anim-finish", 640, 2},
		{"anim-widget-finish", 525, 2},
		{"anim-widget-cancel", 525, 1},
	} {
		if err := composeGIF(raw, out, g.name, g.width, g.every); err != nil {
			return err
		}
	}
	return nil
}

// composeHero puts the light scheduling window and the dark countdown side
// by side, with the widget centred below.
func composeHero(raw, out string) error {
	load := func(name string) (*image.NRGBA, error) {
		img, err := loadPNG(filepath.Join(raw, name+".png"))
		if err != nil {
			return nil, err
		}
		return withFrame(rounded(img, cornerRadius*stillScale), stillScale), nil
	}
	light, err := load("light-main")
	if err != nil {
		return err
	}
	dark, err := load("dark-running")
	if err != nil {
		return err
	}
	widget, err := load("dark-widget")
	if err != nil {
		return err
	}
	gap := -24 * stillScale // the shadow margins already separate them
	width := light.Bounds().Dx() + gap + dark.Bounds().Dx()
	widgetTop := light.Bounds().Dy() - 52*stillScale
	height := widgetTop + widget.Bounds().Dy()
	canvas := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.Draw(canvas, light.Bounds(), light, image.Point{}, draw.Over)
	draw.Draw(canvas, dark.Bounds().Add(image.Pt(light.Bounds().Dx()+gap, 0)), dark, image.Point{}, draw.Over)
	draw.Draw(canvas, widget.Bounds().Add(image.Pt((width-widget.Bounds().Dx())/2, widgetTop)), widget, image.Point{}, draw.Over)
	return savePNG(filepath.Join(out, "hero.png"), canvas)
}

// rounded clips an image to a rounded rectangle with anti-aliased edges.
func rounded(src image.Image, radius float32) *image.NRGBA {
	b := src.Bounds()
	w, h := float32(b.Dx()), float32(b.Dy())
	z := vector.NewRasterizer(b.Dx(), b.Dy())
	const k = 0.5523
	r := radius
	z.MoveTo(r, 0)
	z.LineTo(w-r, 0)
	z.CubeTo(w-r+k*r, 0, w, r-k*r, w, r)
	z.LineTo(w, h-r)
	z.CubeTo(w, h-r+k*r, w-r+k*r, h, w-r, h)
	z.LineTo(r, h)
	z.CubeTo(r-k*r, h, 0, h-r+k*r, 0, h-r)
	z.LineTo(0, r)
	z.CubeTo(0, r-k*r, r-k*r, 0, r, 0)
	z.ClosePath()
	mask := image.NewAlpha(image.Rect(0, 0, b.Dx(), b.Dy()))
	z.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	out := image.NewNRGBA(mask.Bounds())
	draw.DrawMask(out, out.Bounds(), src, b.Min, mask, image.Point{}, draw.Src)
	return out
}

// withFrame places a window on a transparent canvas with a margin and a
// hairline Silver outline, so light windows keep an edge on light pages.
func withFrame(window *image.NRGBA, scale int) *image.NRGBA {
	pad := 36 * scale / 2
	w, h := window.Bounds().Dx(), window.Bounds().Dy()
	canvas := image.NewNRGBA(image.Rect(0, 0, w+2*pad, h+2*pad))
	silhouette := image.NewUniform(frameColor)
	for dy := -scale; dy <= scale; dy += scale {
		for dx := -scale; dx <= scale; dx += scale {
			at := window.Bounds().Add(image.Pt(pad+dx, pad+dy))
			draw.DrawMask(canvas, at, silhouette, image.Point{}, window, image.Point{}, draw.Over)
		}
	}
	draw.Draw(canvas, window.Bounds().Add(image.Pt(pad, pad)), window, image.Point{}, draw.Over)
	return canvas
}

// composeGIF turns a frame folder into a looping GIF. every=2 keeps every
// second frame, for slow scenes. Each frame gets its own palette, because the
// colors change a lot between states; only the area that changed since the
// previous frame is stored, and identical frames are merged.
func composeGIF(raw, out, name string, width, every int) error {
	paths, err := filepath.Glob(filepath.Join(raw, name, "*.png"))
	if err != nil {
		return err
	}
	sort.Strings(paths)
	var frames []*image.NRGBA
	for i := 0; i < len(paths); i += every {
		img, err := loadPNG(paths[i])
		if err != nil {
			return err
		}
		height := int(math.Round(float64(img.Bounds().Dy()) * float64(width) / float64(img.Bounds().Dx())))
		scaled := image.NewNRGBA(image.Rect(0, 0, width, height))
		xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), img, img.Bounds(), xdraw.Src, nil)
		frames = append(frames, scaled)
	}
	if len(frames) == 0 {
		return fmt.Errorf("no frames for %s", name)
	}
	delay := frameDelayMS * every / 10 // GIF delays are in hundredths of a second
	anim := &gif.GIF{Config: image.Config{Width: width, Height: frames[0].Bounds().Dy()}}
	var previous *image.NRGBA
	for _, frame := range frames {
		area := frame.Bounds()
		if previous != nil {
			area = changedArea(previous, frame)
			if area.Empty() {
				anim.Delay[len(anim.Delay)-1] += delay
				continue
			}
		}
		anim.Image = append(anim.Image, quantize(frame, area))
		anim.Delay = append(anim.Delay, delay)
		anim.Disposal = append(anim.Disposal, gif.DisposalNone)
		previous = frame
	}
	anim.Delay[len(anim.Delay)-1] += lastFrameMS / 10
	f, err := os.Create(filepath.Join(out, name+".gif"))
	if err != nil {
		return err
	}
	defer f.Close()
	return gif.EncodeAll(f, anim)
}

func changedArea(a, b *image.NRGBA) image.Rectangle {
	bounds := b.Bounds()
	minX, minY, maxX, maxY := bounds.Max.X, bounds.Max.Y, bounds.Min.X-1, bounds.Min.Y-1
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := a.PixOffset(x, y)
			if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] {
				minX, minY = min(minX, x), min(minY, y)
				maxX, maxY = max(maxX, x), max(maxY, y)
			}
		}
	}
	if maxX < minX {
		return image.Rectangle{}
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

// quantize reduces an area of a frame to 256 colors with median cut.
func quantize(img *image.NRGBA, area image.Rectangle) *image.Paletted {
	counts := map[uint32]int{}
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			i := img.PixOffset(x, y)
			counts[uint32(img.Pix[i])<<16|uint32(img.Pix[i+1])<<8|uint32(img.Pix[i+2])]++
		}
	}
	type entry struct {
		rgb   [3]uint8
		count int
	}
	colors := make([]entry, 0, len(counts))
	for key, n := range counts {
		colors = append(colors, entry{[3]uint8{uint8(key >> 16), uint8(key >> 8), uint8(key)}, n})
	}
	boxes := [][]entry{colors}
	for len(boxes) < 256 {
		// Split the box with the widest channel range at its weighted median.
		best, bestChannel, bestRange := -1, 0, -1
		for i, box := range boxes {
			if len(box) < 2 {
				continue
			}
			for c := 0; c < 3; c++ {
				lo, hi := uint8(255), uint8(0)
				for _, e := range box {
					lo, hi = min(lo, e.rgb[c]), max(hi, e.rgb[c])
				}
				if int(hi)-int(lo) > bestRange {
					best, bestChannel, bestRange = i, c, int(hi)-int(lo)
				}
			}
		}
		if best < 0 || bestRange == 0 {
			break
		}
		box := boxes[best]
		sort.Slice(box, func(i, j int) bool { return box[i].rgb[bestChannel] < box[j].rgb[bestChannel] })
		total := 0
		for _, e := range box {
			total += e.count
		}
		split, seen := 1, 0
		for i, e := range box {
			seen += e.count
			if seen*2 >= total {
				split = max(1, min(len(box)-1, i+1))
				break
			}
		}
		boxes[best] = box[:split]
		boxes = append(boxes, box[split:])
	}
	palette := make(color.Palette, 0, len(boxes))
	for _, box := range boxes {
		var r, g, b, n float64
		for _, e := range box {
			w := float64(e.count)
			r, g, b, n = r+w*float64(e.rgb[0]), g+w*float64(e.rgb[1]), b+w*float64(e.rgb[2]), n+w
		}
		palette = append(palette, color.RGBA{uint8(math.Round(r / n)), uint8(math.Round(g / n)), uint8(math.Round(b / n)), 255})
	}
	out := image.NewPaletted(area, palette)
	nearest := map[uint32]uint8{}
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			i := img.PixOffset(x, y)
			key := uint32(img.Pix[i])<<16 | uint32(img.Pix[i+1])<<8 | uint32(img.Pix[i+2])
			index, ok := nearest[key]
			if !ok {
				index = uint8(palette.Index(color.RGBA{img.Pix[i], img.Pix[i+1], img.Pix[i+2], 255}))
				nearest[key] = index
			}
			out.SetColorIndex(x, y, index)
		}
	}
	return out
}

func loadPNG(path string) (*image.NRGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	out := image.NewNRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Src)
	return out, nil
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	return encoder.Encode(f, img)
}
