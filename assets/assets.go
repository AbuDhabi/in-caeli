// Package assets holds the files embedded in the game binary. Sources for
// generated art are in src/.
package assets

import _ "embed"

// MenuBackground is the main menu's background picture, a JPEG
// (src/menu_background.py, style "print").
//
//go:embed menu.jpg
var MenuBackground []byte
