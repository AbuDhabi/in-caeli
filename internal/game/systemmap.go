package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

const (
	zoomStep    = 1.2 // zoom factor per wheel notch or key press
	panKeySpeed = 10  // px per Update while a pan key is held, before device scale
)

var (
	colorStar  = color.RGBA{0xff, 0xe6, 0x9a, 0xff}
	colorOrbit = color.RGBA{0x3a, 0x4a, 0x6a, 0xff}
)

// systemMap shows one star system.
type systemMap struct {
	g   *Game
	cam Camera

	dragging     bool
	lastX, lastY int // cursor position at the previous Update while dragging
}

func newSystemMap(g *Game) *systemMap {
	return &systemMap{g: g, cam: Camera{Zoom: sim.AU / 300}}
}

func (m *systemMap) Update() error {
	c := &m.cam
	c.W, c.H = float64(m.g.w), float64(m.g.h)

	// Cursor position is in device-independent pixels; the screen is in physical pixels.
	cx, cy := ebiten.CursorPosition()
	sx, sy := float64(cx)*m.g.scale, float64(cy)*m.g.scale

	if _, wy := ebiten.Wheel(); wy != 0 {
		c.ZoomAt(sx, sy, math.Pow(zoomStep, -wy))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		c.ZoomAt(c.W/2, c.H/2, 1/zoomStep)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		c.ZoomAt(c.W/2, c.H/2, zoomStep)
	}

	drag := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	if drag && m.dragging {
		c.Pan(float64(cx-m.lastX)*m.g.scale, float64(cy-m.lastY)*m.g.scale)
	}
	m.dragging, m.lastX, m.lastY = drag, cx, cy

	if !ebiten.IsKeyPressed(ebiten.KeyControl) {
		step := panKeySpeed * m.g.scale
		var dx, dy float64
		if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
			dx += step
		}
		if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
			dx -= step
		}
		if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
			dy += step
		}
		if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
			dy -= step
		}
		c.Pan(dx, dy)
	}
	return nil
}

func (m *systemMap) Draw(dst *ebiten.Image) {
	c := &m.cam
	x, y := c.WorldToScreen(0, 0)
	// Placeholder until M1: a Sun-sized star and a 1 AU orbit.
	vector.StrokeCircle(dst, float32(x), float32(y), float32(sim.AU/c.Zoom), float32(m.g.scale), colorOrbit, true)
	r := math.Max(sim.SolarRadius/c.Zoom, 3*m.g.scale)
	vector.FillCircle(dst, float32(x), float32(y), float32(r), colorStar, true)
}
