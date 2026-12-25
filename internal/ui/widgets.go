package ui

import (
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Theme colors.
var (
	ColorText     = color.RGBA{0xdd, 0xe3, 0xee, 0xff}
	ColorDim      = color.RGBA{0x8a, 0x94, 0xa8, 0xff}
	ColorAccent   = color.RGBA{0x6c, 0xd0, 0xff, 0xff}
	ColorUrgent   = color.RGBA{0xff, 0x7a, 0x6a, 0xff}
	colorPanel    = color.RGBA{0x0c, 0x10, 0x1c, 0xf0}
	colorBorder   = color.RGBA{0x2a, 0x34, 0x4c, 0xff}
	colorButton   = color.RGBA{0x18, 0x20, 0x34, 0xff}
	colorHover    = color.RGBA{0x24, 0x30, 0x4c, 0xff}
	colorSelected = color.RGBA{0x1c, 0x3a, 0x5a, 0xff}
	colorTextSel  = color.RGBA{0x30, 0x62, 0x9c, 0xff} // selected text in a text box
)

// Rect is a screen rectangle in pixels.
type Rect struct{ X, Y, W, H float64 }

// Contains reports whether (x, y) lies inside r.
func (r Rect) Contains(x, y float64) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Inset shrinks r by d on every side.
func (r Rect) Inset(d float64) Rect { return Rect{r.X + d, r.Y + d, max(0, r.W-2*d), max(0, r.H-2*d)} }

// SplitTop returns the top h pixels of r and the rest.
func (r Rect) SplitTop(h float64) (top, rest Rect) {
	h = min(h, r.H)
	return Rect{r.X, r.Y, r.W, h}, Rect{r.X, r.Y + h, r.W, r.H - h}
}

// SplitLeft returns the left w pixels of r and the rest.
func (r Rect) SplitLeft(w float64) (left, rest Rect) {
	w = min(w, r.W)
	return Rect{r.X, r.Y, w, r.H}, Rect{r.X + w, r.Y, r.W - w, r.H}
}

// VList lays out n rows of height rowH from the top of r. Rows that do not
// fit completely are left out, so the result may be shorter than n.
func VList(r Rect, n int, rowH float64) []Rect {
	fit := min(n, int(math.Floor(r.H/rowH+1e-9)))
	rows := make([]Rect, max(fit, 0))
	for i := range rows {
		rows[i] = Rect{r.X, r.Y + float64(i)*rowH, r.W, rowH}
	}
	return rows
}

// HSplit divides r into n columns of equal width.
func HSplit(r Rect, n int) []Rect {
	cols := make([]Rect, n)
	for i := range cols {
		cols[i] = Rect{r.X + r.W*float64(i)/float64(n), r.Y, r.W / float64(n), r.H}
	}
	return cols
}

// TooltipRect places a w×h tooltip below and right of the cursor (mx, my),
// moved left or up as needed to stay inside screen.
func TooltipRect(w, h, mx, my, gap float64, screen Rect) Rect {
	x, y := mx+gap, my+gap
	if x+w > screen.X+screen.W {
		x = mx - gap - w
	}
	if y+h > screen.Y+screen.H {
		y = my - gap - h
	}
	return Rect{max(x, screen.X), max(y, screen.Y), w, h}
}

// Input is the mouse state for one Update, in screen pixels.
type Input struct {
	X, Y    float64
	Pressed bool    // left button went down this Update
	Held    bool    // left button is down
	Wheel   float64 // vertical wheel movement this Update; positive is up
}

// Clicked reports whether the left button went down inside r.
func (in Input) Clicked(r Rect) bool { return in.Pressed && r.Contains(in.X, in.Y) }

// Painter draws widgets. Sizes scale with Scale (device scale × UI scale).
type Painter struct {
	Fonts *Fonts
	Scale float64
	Icons []Icon // drawn in Label text in place of IconRune(i)
}

// TextSize is the default text size in pixels.
func (p *Painter) TextSize() float64 { return 13 * p.Scale }

// LineHeight is the distance between lines of text in pixels.
func (p *Painter) LineHeight() float64 { return p.TextSize() * lineSpacing }

// RowHeight is the height of one list or table row in pixels.
func (p *Painter) RowHeight() float64 { return 20 * p.Scale }

// Pad is the default padding in pixels.
func (p *Painter) Pad() float64 { return 6 * p.Scale }

func fill(dst *ebiten.Image, r Rect, clr color.Color) {
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), clr, false)
}

// Panel draws a panel background with a border.
func (p *Painter) Panel(dst *ebiten.Image, r Rect) {
	fill(dst, r, colorPanel)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), float32(p.Scale), colorBorder, false)
}

// Label draws one or more lines of text with the top-left corner at (x, y).
func (p *Painter) Label(dst *ebiten.Image, s string, x, y float64, clr color.Color) {
	if p.hasIcons(s) {
		p.richText(dst, s, x, y, clr)
		return
	}
	DrawText(dst, s, p.Fonts.Regular, x, y, p.TextSize(), clr)
}

// Mono draws text in the monospaced font.
func (p *Painter) Mono(dst *ebiten.Image, s string, x, y float64, clr color.Color) {
	DrawText(dst, s, p.Fonts.Mono, x, y, p.TextSize(), clr)
}

// Measure returns the size of s in the regular font.
func (p *Painter) Measure(s string) (w, h float64) {
	if p.hasIcons(s) {
		return p.measureRich(s)
	}
	return MeasureText(s, p.Fonts.Regular, p.TextSize())
}

// Fit returns s cut to fit width w in the regular font, ending in "…" when cut.
func (p *Painter) Fit(s string, w float64) string {
	if fw, _ := p.Measure(s); fw <= w {
		return s
	}
	rs := []rune(s)
	for len(rs) > 0 {
		rs = rs[:len(rs)-1]
		cut := strings.TrimRight(string(rs), " ")
		if fw, _ := p.Measure(cut + "…"); fw <= w {
			return cut + "…"
		}
	}
	return ""
}

// MeasureMono returns the size of s in the monospaced font.
func (p *Painter) MeasureMono(s string) (w, h float64) {
	return MeasureText(s, p.Fonts.Mono, p.TextSize())
}

// Button draws a button. hover is whether the cursor is over it, selected
// whether it shows an active state.
func (p *Painter) Button(dst *ebiten.Image, r Rect, label string, hover, selected bool) {
	bg := colorButton
	switch {
	case selected:
		bg = colorSelected
	case hover:
		bg = colorHover
	}
	fill(dst, r, bg)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), float32(p.Scale), colorBorder, false)
	x, y := p.ButtonText(r, label)
	p.Label(dst, label, x, y, ColorText)
}

// ButtonText returns where Button draws label in r.
func (p *Painter) ButtonText(r Rect, label string) (x, y float64) {
	_, h := p.Measure(label)
	return r.X + p.Pad(), r.Y + (r.H-h)/2
}

// Tooltip draws text in a box near the cursor, inside screen.
func (p *Painter) Tooltip(dst *ebiten.Image, s string, mx, my float64, screen Rect) {
	w, h := p.Measure(s)
	r := TooltipRect(w+2*p.Pad(), h+2*p.Pad(), mx, my, 12*p.Scale, screen)
	p.Panel(dst, r)
	p.Label(dst, s, r.X+p.Pad(), r.Y+p.Pad(), ColorText)
}

// TextBox draws a one-line text input showing s. e is the caret and
// selection of a focused box, nil when it is not focused.
func (p *Painter) TextBox(dst *ebiten.Image, r Rect, s, placeholder string, e *TextEdit) {
	bg := colorButton
	if e != nil {
		bg = colorHover
	}
	fill(dst, r, bg)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), float32(p.Scale), colorBorder, false)
	_, h := p.Measure("Ag")
	x, y := r.X+p.Pad(), r.Y+(r.H-h)/2
	if e == nil && s == "" {
		p.Label(dst, placeholder, x, y, ColorDim)
		return
	}
	if e != nil {
		rs := []rune(s)
		at := func(i int) float64 {
			w, _ := p.Measure(string(rs[:min(max(i, 0), len(rs))]))
			return x + w
		}
		if a, b := e.Selection(); a != b {
			fill(dst, Rect{at(a), y, at(b) - at(a), h}, colorTextSel)
		}
		if e.CaretVisible() {
			fill(dst, Rect{at(e.Caret), y, max(1, p.Scale), h}, ColorText)
		}
	}
	p.Label(dst, s, x, y, ColorText)
}

// SliderValue maps screen x inside slider r to a value from lo to hi,
// rounded to a multiple of step and clamped to the range.
func SliderValue(r Rect, x, lo, hi, step float64) float64 {
	t := min(max((x-r.X)/r.W, 0), 1)
	v := lo + t*(hi-lo)
	if step > 0 {
		v = lo + math.Round((v-lo)/step)*step
	}
	return min(max(v, lo), hi)
}

// SliderX returns the screen x of value v on slider r; SliderValue inverts it.
func SliderX(r Rect, v, lo, hi float64) float64 {
	return r.X + r.W*min(max((v-lo)/(hi-lo), 0), 1)
}

// Slider draws a horizontal slider with its knob at value v.
func (p *Painter) Slider(dst *ebiten.Image, r Rect, v, lo, hi float64, hover bool) {
	cy := r.Y + r.H/2
	fill(dst, Rect{r.X, cy - p.Scale, r.W, 2 * p.Scale}, colorBorder)
	clr := ColorDim
	if hover {
		clr = ColorAccent
	}
	x := SliderX(r, v, lo, hi)
	vector.FillCircle(dst, float32(x), float32(cy), float32(r.H/3), clr, true)
}

// SliderMarks marks the limits from and to of the values from lo to hi that
// slider r can take.
func (p *Painter) SliderMarks(dst *ebiten.Image, r Rect, from, to, lo, hi float64) {
	for _, v := range []float64{from, to} {
		if v > lo && v < hi {
			fill(dst, Rect{SliderX(r, v, lo, hi) - p.Scale, r.Y, 2 * p.Scale, r.H}, ColorAccent)
		}
	}
}

// Bar draws a progress bar filled to share (0 to 1).
func (p *Painter) Bar(dst *ebiten.Image, r Rect, share float64) {
	fill(dst, r, colorButton)
	fill(dst, Rect{r.X, r.Y, r.W * min(max(share, 0), 1), r.H}, colorSelected)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), float32(p.Scale), colorBorder, false)
}
