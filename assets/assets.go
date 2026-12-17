// Package assets holds the files embedded in the game binary. Sources for
// generated art are in src/.
package assets

import _ "embed"

// MenuBackground is the main menu's background picture, a JPEG
// (src/menu_background.py, style "print").
//
//go:embed menu.jpg
var MenuBackground []byte

// DejaVuSans and DejaVuSansMono are fallback fonts for glyphs the Go fonts
// lack, such as ⊕ and ☉ (Bitstream Vera license, DejaVu-LICENSE.txt).
//
//go:embed DejaVuSans.ttf
var DejaVuSans []byte

//go:embed DejaVuSansMono.ttf
var DejaVuSansMono []byte
