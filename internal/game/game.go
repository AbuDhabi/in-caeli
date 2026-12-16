// Package game implements ebiten.Game: screens, input, camera and rendering.
package game

import (
	"image"
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/AbuDhabi/in-caeli/internal/gen"
	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

var (
	colorBackground = color.RGBA{0x05, 0x07, 0x10, 0xff}
	colorText       = ui.ColorText
)

// Screen is a main view. Only the current screen gets Update and Draw
// calls. Screens draw inside g.frame.main.
type Screen interface {
	Update() error
	Draw(dst *ebiten.Image)
}

// Game is the ebiten.Game implementation.
type Game struct {
	world   *sim.World
	p       ui.Painter
	screens [len(navItems)]Screen
	current int // index into screens and navItems

	selected sim.BodyID   // selected body, or sim.NoBody
	colony   sim.ColonyID // colony shown on colony screens

	speed       int    // 0 is paused
	resumeSpeed int    // speed that Space resumes to
	updates     uint64 // Update calls since start
	debug       bool   // debug overlay shown

	// Input for this Update. typing is set by a screen whose text box has
	// focus; global keys are ignored then.
	in         ui.Input
	typed      []rune
	backspaces int
	typing     bool

	scale float64 // device scale factor
	w, h  int     // screen size, px
	frame frame
}

// New creates a game with a new world from a random seed, starting paused
// on the system map.
// TODO(M4): the new game screen sets the seed.
func New() (*Game, error) {
	fonts, err := ui.LoadFonts()
	if err != nil {
		return nil, err
	}
	w := gen.NewWorld(rand.Uint64())
	g := &Game{world: w, p: ui.Painter{Fonts: fonts, Scale: 1}, selected: sim.NoBody, resumeSpeed: 1, scale: 1}
	for i, n := range navItems {
		g.screens[i] = &placeholder{g: g, name: n.name}
	}
	g.screens[navSystem] = newSystemMap(g)
	g.screens[navColonies] = &coloniesScreen{g: g}
	g.screens[navEconomy] = &economyScreen{g: g}
	g.screens[navResearch] = &researchScreen{g: g, drag: -1}
	return g, nil
}

// Update reads global input, runs sim ticks, then updates the current screen.
func (g *Game) Update() error {
	cx, cy := ebiten.CursorPosition()
	g.in = ui.Input{X: float64(cx) * g.scale, Y: float64(cy) * g.scale,
		Pressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Held:    ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)}
	g.typed = ebiten.AppendInputChars(g.typed[:0])
	g.backspaces = 0
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		g.backspaces = 1
	}

	for i, n := range navItems {
		if inpututil.IsKeyJustPressed(n.key) || g.in.Clicked(g.navButton(i)) {
			g.current = i
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF12) {
		g.debug = !g.debug
	}
	if !g.typing {
		g.handleSpeedKeys()
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.selected = sim.NoBody
		}
	}
	if !g.typing && len(g.typed) > 0 {
		g.typed = g.typed[:0] // keys typed as hotkeys are not text
	}

	for range ticksForUpdate(g.speed, g.updates) {
		g.world.Tick()
		if g.world.PauseRequested {
			g.world.PauseRequested = false
			g.speed = 0
			break
		}
	}
	g.updates++
	g.typing = false
	return g.screens[g.current].Update()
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

// Draw draws the current screen inside the frame, then the frame.
func (g *Game) Draw(dst *ebiten.Image) {
	dst.Fill(colorBackground)
	m := g.frame.main
	sub := dst.SubImage(image.Rect(int(m.X), int(m.Y), int(m.X+m.W), int(m.Y+m.H))).(*ebiten.Image)
	g.screens[g.current].Draw(sub)
	g.drawFrame(dst)
}

// Layout returns the screen size in physical pixels so text stays sharp on
// HiDPI screens, and lays out the frame.
// TODO(M4): multiply by the display.ui_scale setting.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.scale = ebiten.Monitor().DeviceScaleFactor()
	g.p.Scale = g.scale
	g.w = int(float64(outsideWidth) * g.scale)
	g.h = int(float64(outsideHeight) * g.scale)
	g.frame = layoutFrame(float64(g.w), float64(g.h), g.scale)
	return g.w, g.h
}
