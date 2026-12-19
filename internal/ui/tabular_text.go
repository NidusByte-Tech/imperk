package ui

import (
	"image/color"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// tabularText draws a time such as 00:04:59 with every digit in a cell of
// the same width. Manrope's digits have different widths and Fyne cannot
// turn on tabular figures, so a ticking countdown would otherwise shift
// sideways each second. Set Text, Color, or TextSize and call Refresh.
type tabularText struct {
	widget.BaseWidget
	Text     string
	Color    color.Color
	TextSize float32
}

func newTabularText(text string, size float32, shade color.Color) *tabularText {
	t := &tabularText{Text: text, Color: shade, TextSize: size}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tabularText) CreateRenderer() fyne.WidgetRenderer {
	r := &tabularTextRenderer{text: t}
	r.Refresh()
	return r
}

var tabularStyle = fyne.TextStyle{Monospace: true} // Manrope in this theme

// cellWidth is the width a character takes: the widest digit for digits,
// its own width otherwise.
func (t *tabularText) cellWidth(char rune) float32 {
	if unicode.IsDigit(char) {
		widest := float32(0)
		for digit := '0'; digit <= '9'; digit++ {
			widest = max(widest, fyne.MeasureText(string(digit), t.TextSize, tabularStyle).Width)
		}
		return widest
	}
	return fyne.MeasureText(string(char), t.TextSize, tabularStyle).Width
}

type tabularTextRenderer struct {
	text  *tabularText
	cells []*canvas.Text
	width []float32
}

func (r *tabularTextRenderer) Destroy() {}

func (r *tabularTextRenderer) Objects() []fyne.CanvasObject {
	objects := make([]fyne.CanvasObject, len(r.cells))
	for i, cell := range r.cells {
		objects[i] = cell
	}
	return objects
}

func (r *tabularTextRenderer) MinSize() fyne.Size {
	width := float32(0)
	for _, w := range r.width {
		width += w
	}
	return fyne.NewSize(width, fyne.MeasureText("0", r.text.TextSize, tabularStyle).Height)
}

func (r *tabularTextRenderer) Layout(size fyne.Size) {
	x := (size.Width - r.MinSize().Width) / 2
	for i, cell := range r.cells {
		cell.Resize(fyne.NewSize(r.width[i], size.Height))
		cell.Move(fyne.NewPos(x, 0))
		x += r.width[i]
	}
}

func (r *tabularTextRenderer) Refresh() {
	chars := []rune(r.text.Text)
	for len(r.cells) < len(chars) {
		cell := canvas.NewText("", r.text.Color)
		cell.Alignment = fyne.TextAlignCenter
		cell.TextStyle = tabularStyle
		r.cells = append(r.cells, cell)
	}
	r.cells = r.cells[:len(chars)]
	r.width = r.width[:0]
	for i, char := range chars {
		cell := r.cells[i]
		cell.Text, cell.Color, cell.TextSize = string(char), r.text.Color, r.text.TextSize
		r.width = append(r.width, r.text.cellWidth(char))
		cell.Refresh()
	}
	r.Layout(r.text.Size())
}
