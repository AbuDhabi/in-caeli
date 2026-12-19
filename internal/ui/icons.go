package ui

import (
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Icon is a small square image drawn inline in text. Text marks icon i of
// Painter.Icons with the rune IconRune(i), from the Unicode private use
// area. Label and Measure draw and size it, IconAt finds it under the
// cursor for a tooltip, and table filters match its name.
type Icon struct {
	Img  *ebiten.Image // square
	Name string        // the tooltip
}

const iconBase = 0xE000

// IconRune returns the rune that marks icon i in text.
func IconRune(i int) rune { return iconBase + rune(i) }

// span is a piece of one line of text, an icon (icon >= 0) or text,
// from x0 to x1 relative to the start of the line.
type span struct {
	text   string
	icon   int
	x0, x1 float64
}

// spans splits line into text and icon spans. Runes of icons 0 to n-1 are
// icons iconW wide; measure gives the width of text.
func spans(line string, n int, measure func(string) float64, iconW float64) []span {
	var out []span
	x, start := 0.0, 0
	flush := func(end int) {
		if end > start {
			w := measure(line[start:end])
			out = append(out, span{text: line[start:end], icon: -1, x0: x, x1: x + w})
			x += w
		}
	}
	for i, r := range line {
		if k := int(r - iconBase); k >= 0 && k < n {
			flush(i)
			out = append(out, span{icon: k, x0: x, x1: x + iconW})
			x += iconW
			start = i + len(string(r))
		}
	}
	flush(len(line))
	return out
}

func (p *Painter) hasIcons(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { k := int(r - iconBase); return k >= 0 && k < len(p.Icons) })
}

// iconW is the advance of an icon in text.
func (p *Painter) iconW() float64 { return 1.15 * p.TextSize() }

func (p *Painter) spans(line string) []span {
	return spans(line, len(p.Icons), func(s string) float64 { w, _ := MeasureText(s, p.Fonts.Regular, p.TextSize()); return w }, p.iconW())
}

// richText draws s like DrawText, with icons in place of their runes.
func (p *Painter) richText(dst *ebiten.Image, s string, x, y float64, clr color.Color) {
	size := p.TextSize()
	for i, line := range strings.Split(s, "\n") {
		ly := y + float64(i)*p.LineHeight()
		for _, sp := range p.spans(line) {
			if sp.icon < 0 {
				DrawText(dst, sp.text, p.Fonts.Regular, x+sp.x0, ly, size, clr)
				continue
			}
			img := p.Icons[sp.icon].Img
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(size/float64(img.Bounds().Dx()), size/float64(img.Bounds().Dy()))
			op.GeoM.Translate(x+sp.x0+(p.iconW()-size)/2, ly+(p.LineHeight()-size)/2)
			dst.DrawImage(img, op)
		}
	}
}

// measureRich returns the size of s as richText draws it.
func (p *Painter) measureRich(s string) (w, h float64) {
	lines := strings.Split(s, "\n")
	for _, line := range lines {
		if sp := p.spans(line); len(sp) > 0 {
			w = max(w, sp[len(sp)-1].x1)
		}
	}
	return w, float64(len(lines)) * p.LineHeight()
}

// IconAt returns the name of the icon under (mx, my) in s drawn by Label
// at (x, y), or "".
func (p *Painter) IconAt(s string, x, y, mx, my float64) string {
	if my < y || !p.hasIcons(s) {
		return ""
	}
	lines := strings.Split(s, "\n")
	i := int((my - y) / p.LineHeight())
	if i >= len(lines) {
		return ""
	}
	for _, sp := range p.spans(lines[i]) {
		if sp.icon >= 0 && mx >= x+sp.x0 && mx < x+sp.x1 {
			return p.Icons[sp.icon].Name
		}
	}
	return ""
}

// Plain returns s with icon runes replaced by their names.
func (p *Painter) Plain(s string) string {
	if !p.hasIcons(s) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		if k := int(r - iconBase); k >= 0 && k < len(p.Icons) {
			b.WriteString(p.Icons[k].Name)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
