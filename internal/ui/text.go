// Package ui is a small immediate-mode toolkit for the game client.
package ui

import (
	"bytes"
	"fmt"
	"image/color"

	"github.com/AbuDhabi/in-caeli/assets"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// Font is a Go font with a DejaVu fallback for glyphs the Go font lacks,
// such as ⊕ and ☉.
type Font struct {
	main, fallback *text.GoTextFaceSource
}

func (f *Font) face(size float64) text.Face {
	m, _ := text.NewMultiFace(&text.GoTextFace{Source: f.main, Size: size}, &text.GoTextFace{Source: f.fallback, Size: size})
	return m
}

// Fonts holds the parsed fonts. Load once with LoadFonts.
type Fonts struct {
	Regular *Font
	Mono    *Font
}

// LoadFonts parses the embedded fonts.
func LoadFonts() (*Fonts, error) {
	var srcs [4]*text.GoTextFaceSource
	for i, f := range []struct {
		name string
		ttf  []byte
	}{{"Go Regular", goregular.TTF}, {"DejaVu Sans", assets.DejaVuSans}, {"Go Mono", gomono.TTF}, {"DejaVu Sans Mono", assets.DejaVuSansMono}} {
		src, err := text.NewGoTextFaceSource(bytes.NewReader(f.ttf))
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", f.name, err)
		}
		srcs[i] = src
	}
	return &Fonts{Regular: &Font{srcs[0], srcs[1]}, Mono: &Font{srcs[2], srcs[3]}}, nil
}

// lineSpacing is the line height as a multiple of the text size.
const lineSpacing = 1.3

// DrawText draws s with its top-left corner at (x, y). size is in pixels.
// Lines split by '\n' are spaced lineSpacing times the size apart.
func DrawText(dst *ebiten.Image, s string, f *Font, x, y, size float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	op.LineSpacing = size * lineSpacing
	text.Draw(dst, s, f.face(size), op)
}

// MeasureText returns the width and height in pixels of s as DrawText draws it.
func MeasureText(s string, f *Font, size float64) (w, h float64) {
	return text.Measure(s, f.face(size), size*lineSpacing)
}
