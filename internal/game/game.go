// Package game implements ebiten.Game: screens, input, camera and rendering.
package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

var (
	colorBackground = color.RGBA{0x05, 0x07, 0x10, 0xff}
	colorText       = color.RGBA{0xdd, 0xe3, 0xee, 0xff}
)

// Screen is one entry of the screen stack. Only the top screen gets Update
// and Draw calls.
type Screen interface {
	Update() error
	Draw(dst *ebiten.Image)
}

// Game is the ebiten.Game implementation.
type Game struct {
	world   *sim.World
	fonts   *ui.Fonts
	screens []Screen

	speed       int    // 0 is paused
	resumeSpeed int    // speed that Space resumes to
	updates     uint64 // Update calls since start
	debug       bool   // debug overlay shown

	scale float64 // device scale factor
	w, h  int     // screen size, px
}

// New creates a game with a new world, starting paused on the system map.
func New() (*Game, error) {
	fonts, err := ui.LoadFonts()
	if err != nil {
		return nil, err
	}
	g := &Game{world: &sim.World{}, fonts: fonts, resumeSpeed: 1, scale: 1}
	g.screens = []Screen{newSystemMap(g)}
	return g, nil
}

func (g *Game) top() Screen { return g.screens[len(g.screens)-1] }

// Update reads global input, runs sim ticks, then updates the top screen.
func (g *Game) Update() error {
	g.handleSpeedKeys()
	if inpututil.IsKeyJustPressed(ebiten.KeyF12) {
		g.debug = !g.debug
	}
	for range ticksForUpdate(g.speed, g.updates) {
		g.world.Tick()
	}
	g.updates++
	return g.top().Update()
}

func (g *Game) handleSpeedKeys() {
	if ebiten.IsKeyPressed(ebiten.KeyControl) {
		return
	}
	set := func(s int) {
		g.speed = max(0, min(s, maxSpeed))
		if g.speed > 0 {
			g.resumeSpeed = g.speed
		}
	}
	digits := []ebiten.Key{ebiten.KeyDigit1, ebiten.KeyDigit2, ebiten.KeyDigit3, ebiten.KeyDigit4}
	for i, k := range digits {
		if inpututil.IsKeyJustPressed(k) {
			set(i + 1)
		}
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		if g.speed == 0 {
			g.speed = g.resumeSpeed
		} else {
			g.speed = 0
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyEqual), inpututil.IsKeyJustPressed(ebiten.KeyKPAdd):
		set(g.speed + 1)
	case inpututil.IsKeyJustPressed(ebiten.KeyMinus), inpututil.IsKeyJustPressed(ebiten.KeyKPSubtract):
		set(g.speed - 1)
	}
}

// Draw draws the top screen, the date and speed, and the debug overlay.
func (g *Game) Draw(dst *ebiten.Image) {
	dst.Fill(colorBackground)
	g.top().Draw(dst)

	speed := fmt.Sprintf("speed %d", g.speed)
	if g.speed == 0 {
		speed = "PAUSED"
	}
	g.text(dst, g.world.Time.String()+"   "+speed, 8, 6, 16, false)

	if g.debug {
		lines := fmt.Sprintf("TPS %.1f  FPS %.1f\n%s  speed %d",
			ebiten.ActualTPS(), ebiten.ActualFPS(), g.world.Time, g.speed)
		if m, ok := g.top().(*systemMap); ok {
			c := m.cam
			lines += fmt.Sprintf("\ncamera %.4f, %.4f AU\nzoom %.4g m/px", c.X/sim.AU, c.Y/sim.AU, c.Zoom)
		}
		g.text(dst, lines, 8, 32, 13, true)
	}
}

// text draws s at (x, y) with size given in device-independent pixels.
func (g *Game) text(dst *ebiten.Image, s string, x, y, size float64, mono bool) {
	src := g.fonts.Regular
	if mono {
		src = g.fonts.Mono
	}
	ui.DrawText(dst, s, src, x*g.scale, y*g.scale, size*g.scale, colorText)
}

// Layout returns the screen size in physical pixels so text stays sharp on
// HiDPI screens.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.scale = ebiten.Monitor().DeviceScaleFactor()
	g.w = int(float64(outsideWidth) * g.scale)
	g.h = int(float64(outsideHeight) * g.scale)
	return g.w, g.h
}
