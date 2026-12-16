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
	zoomStep     = 1.2 // zoom factor per wheel notch or key press
	panKeySpeed  = 10  // px per Update while a pan key is held, before device scale
	minMoonOrbit = 8   // px; moons show when their orbit is at least this wide, before device scale
	orbitSteps   = 128 // line segments per orbit ellipse
	labelSize    = 12  // px, before device scale
)

var (
	colorOrbit     = color.RGBA{0x2a, 0x36, 0x52, 0xff}
	colorBelt      = color.RGBA{0x1c, 0x1a, 0x16, 0x30} // premultiplied alpha
	colorLabel     = color.RGBA{0x9a, 0xa6, 0xbb, 0xff}
	colorSelection = color.RGBA{0x6c, 0xd0, 0xff, 0xff}
	colorPanel     = color.RGBA{0x0c, 0x10, 0x1c, 0xe0}

	// Real star colors by class, O to M.
	classColors = [...]color.RGBA{
		{0x9b, 0xb0, 0xff, 0xff}, {0xaa, 0xbf, 0xff, 0xff}, {0xca, 0xd7, 0xff, 0xff},
		{0xf8, 0xf7, 0xff, 0xff}, {0xff, 0xe6, 0x9a, 0xff}, {0xff, 0xbb, 0x6b, 0xff}, {0xff, 0x8a, 0x5c, 0xff},
	}
	kindColors = map[sim.BodyKind]color.RGBA{
		sim.KindDwarfPlanet: {0x99, 0x92, 0x88, 0xff},
		sim.KindRocky:       {0xb8, 0x9a, 0x78, 0xff},
		sim.KindSuperEarth:  {0xa8, 0x8a, 0x6a, 0xff},
		sim.KindSubNeptune:  {0x7a, 0xb8, 0xc8, 0xff},
		sim.KindIcyWorld:    {0xd8, 0xe8, 0xf0, 0xff},
		sim.KindIceGiant:    {0x6a, 0x9c, 0xe0, 0xff},
		sim.KindGasGiant:    {0xd8, 0xb0, 0x80, 0xff},
	}
	colorHome = color.RGBA{0x5c, 0xc8, 0x7a, 0xff}
)

// systemMap shows one star system.
type systemMap struct {
	g   *Game
	cam Camera

	selected sim.BodyID
	follow   bool // camera follows the selected body

	dragging     bool
	lastX, lastY int // cursor position at the previous Update while dragging
}

func newSystemMap(g *Game) *systemMap {
	return &systemMap{g: g, selected: sim.NoBody}
}

// view is a body as drawn on screen.
type view struct {
	id   sim.BodyID
	x, y float64 // screen position, px
	r    float64 // drawn radius, px
}

// views returns the bodies to draw, in body ID order. Belts are left out.
func (m *systemMap) views() []view {
	w, c, scale := m.g.world, &m.cam, m.g.scale
	var vs []view
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if b.Kind.IsBelt() {
			continue
		}
		moon := b.Parent != sim.NoBody && b.Parent != 0
		if moon && b.Orbit.A/c.Zoom < minMoonOrbit*scale {
			continue
		}
		minR := 3.0
		switch {
		case b.Kind == sim.KindStar:
			minR = 5
		case b.Kind.IsGiant():
			minR = 4
		case moon:
			minR = 2
		}
		x, y := c.WorldToScreen(w.BodyPosition(b.ID, w.Time))
		vs = append(vs, view{id: b.ID, x: x, y: y, r: math.Max(b.Radius/c.Zoom, minR*scale)})
	}
	return vs
}

func (m *systemMap) Update() error {
	c, w := &m.cam, m.g.world
	c.W, c.H = float64(m.g.w), float64(m.g.h)
	if c.Zoom == 0 && c.W > 0 {
		// Start with the home world's orbit filling a third of the view.
		c.Zoom = 6 * w.Bodies[w.Home].Orbit.A / math.Min(c.W, c.H)
	}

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
	if drag && m.dragging && (cx != m.lastX || cy != m.lastY) {
		c.Pan(float64(cx-m.lastX)*m.g.scale, float64(cy-m.lastY)*m.g.scale)
		m.follow = false
	}
	m.dragging, m.lastX, m.lastY = drag, cx, cy

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		vs := m.views()
		ts := make([]target, len(vs))
		for i, v := range vs {
			ts[i] = target{v.x, v.y, v.r}
		}
		m.selected, m.follow = sim.NoBody, false
		if i := hitTest(ts, sx, sy, 6*m.g.scale); i >= 0 {
			m.selected = vs[i].id
		}
	}

	if !ebiten.IsKeyPressed(ebiten.KeyControl) {
		m.handleKeys()
	}
	if m.follow && m.selected != sim.NoBody {
		c.X, c.Y = w.BodyPosition(m.selected, w.Time)
	}
	return nil
}

func (m *systemMap) handleKeys() {
	c, w := &m.cam, m.g.world
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		m.selected, m.follow = sim.NoBody, false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		id := m.selected
		if id == sim.NoBody {
			id = w.Home
		}
		c.X, c.Y = w.BodyPosition(id, w.Time)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF) && m.selected != sim.NoBody {
		m.follow = !m.follow
	}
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
	if dx != 0 || dy != 0 {
		c.Pan(dx, dy)
		m.follow = false
	}
}

func (m *systemMap) Draw(dst *ebiten.Image) {
	w, c, scale := m.g.world, &m.cam, m.g.scale
	if c.Zoom == 0 {
		return // not laid out yet
	}
	vs := m.views()
	shown := make(map[sim.BodyID]bool, len(vs))
	for _, v := range vs {
		shown[v.id] = true
	}

	// Belts and orbits first, bodies on top.
	sx, sy := c.WorldToScreen(0, 0)
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if b.Kind.IsBelt() {
			vector.StrokeCircle(dst, float32(sx), float32(sy), float32(b.Orbit.A/c.Zoom),
				float32(math.Max(b.BeltWidth/c.Zoom, scale)), colorBelt, true)
		} else if shown[b.ID] && b.Parent != sim.NoBody {
			m.drawOrbit(dst, b)
		}
	}
	for _, v := range vs {
		vector.FillCircle(dst, float32(v.x), float32(v.y), float32(v.r), bodyColor(w, v.id), true)
		if v.id == m.selected {
			vector.StrokeCircle(dst, float32(v.x), float32(v.y), float32(v.r+4*scale), float32(1.5*scale), colorSelection, true)
		}
	}

	// Labels: selected body first, then in ID order (star, planets, moons).
	order := make([]view, 0, len(vs))
	for _, v := range vs {
		if v.id == m.selected {
			order = append(order, v)
		}
	}
	for _, v := range vs {
		if v.id != m.selected {
			order = append(order, v)
		}
	}
	size := labelSize * scale
	rs := make([]rect, len(order))
	for i, v := range order {
		tw, th := m.g.measureText(w.Bodies[v.id].Name, size, false)
		rs[i] = rect{v.x + v.r + 3*scale, v.y - th/2, tw, th}
	}
	for i, ok := range placeLabels(rs) {
		if ok {
			m.g.drawText(dst, w.Bodies[order[i].id].Name, rs[i].x, rs[i].y, size, false, colorLabel)
		}
	}

	if m.selected != sim.NoBody {
		m.drawDetails(dst)
	}
}

// drawOrbit draws the orbit ellipse of b around its parent's current position.
func (m *systemMap) drawOrbit(dst *ebiten.Image, b *sim.Body) {
	w, c := m.g.world, &m.cam
	o := b.Orbit
	px, py := w.BodyPosition(b.Parent, w.Time)
	sinW, cosW := math.Sincos(o.ArgPeriapsis)
	semiMinor := o.A * math.Sqrt(1-o.E*o.E)
	var path vector.Path
	for i := range orbitSteps + 1 {
		sinE, cosE := math.Sincos(2 * math.Pi * float64(i) / orbitSteps)
		ox, oy := o.A*(cosE-o.E), semiMinor*sinE
		x, y := c.WorldToScreen(px+ox*cosW-oy*sinW, py+ox*sinW+oy*cosW)
		if i == 0 {
			path.MoveTo(float32(x), float32(y))
		} else {
			path.LineTo(float32(x), float32(y))
		}
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(colorOrbit)
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(m.g.scale)}, op)
}

func (m *systemMap) drawDetails(dst *ebiten.Image) {
	s := bodyDetails(m.g.world, m.selected)
	size := 13 * m.g.scale
	tw, th := m.g.measureText(s, size, true)
	pad := 8 * m.g.scale
	x, y := pad, float64(m.g.h)-th-3*pad
	vector.FillRect(dst, float32(x), float32(y), float32(tw+2*pad), float32(th+2*pad), colorPanel, false)
	m.g.drawText(dst, s, x+pad, y+pad, size, true, colorText)
}

func bodyColor(w *sim.World, id sim.BodyID) color.RGBA {
	b := &w.Bodies[id]
	if id == w.Home {
		return colorHome
	}
	if s := b.Star; s != nil {
		switch s.Stage {
		case sim.MainSequence, sim.Giant:
			return classColors[s.Class]
		case sim.BrownDwarf:
			return color.RGBA{0x8a, 0x4b, 0x3a, 0xff}
		case sim.BlackHole:
			return color.RGBA{0x30, 0x30, 0x38, 0xff}
		}
		return color.RGBA{0xee, 0xf4, 0xff, 0xff} // white dwarf, neutron star
	}
	return kindColors[b.Kind]
}
