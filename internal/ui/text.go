// Package ui is a small immediate-mode toolkit for the game client.
package ui

import (
	"bytes"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

// Fonts holds the parsed font sources. Load once with LoadFonts.
type Fonts struct {
	Regular *text.GoTextFaceSource
	Mono    *text.GoTextFaceSource
}

// LoadFonts parses the embedded Go fonts.
func LoadFonts() (*Fonts, error) {
	reg, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, fmt.Errorf("load Go Regular: %w", err)
	}
	mono, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		return nil, fmt.Errorf("load Go Mono: %w", err)
	}
	return &Fonts{Regular: reg, Mono: mono}, nil
}

// DrawText draws s with its top-left corner at (x, y). size is in pixels.
// Lines split by '\n' are spaced 1.3 times the size apart.
func DrawText(dst *ebiten.Image, s string, src *text.GoTextFaceSource, x, y, size float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	op.LineSpacing = size * 1.3
	text.Draw(dst, s, &text.GoTextFace{Source: src, Size: size}, op)
}

// MeasureText returns the width and height in pixels of s as DrawText draws it.
func MeasureText(s string, src *text.GoTextFaceSource, size float64) (w, h float64) {
	return text.Measure(s, &text.GoTextFace{Source: src, Size: size}, size*1.3)
}
