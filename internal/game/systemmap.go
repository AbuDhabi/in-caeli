package game

import (
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

const (
	zoomStep     = 1.2 // zoom factor per wheel notch or key press
	panKeySpeed  = 10  // px per Update while a pan key is held, before device scale
	boxMin       = 5   // px a left drag must move to draw a selection box, before device scale
	minMoonOrbit = 8   // px; moons show when their orbit is at least this wide, before device scale
	labelSize    = 12  // px, before device scale
)

var (
	colorOrbit     = color.RGBA{0x2a, 0x36, 0x52, 0xff}
	colorBelt      = color.RGBA{0x1c, 0x1a, 0x16, 0x30} // premultiplied alpha
	colorLabel     = color.RGBA{0x9a, 0xa6, 0xbb, 0xff}
	colorSelection = color.RGBA{0x6c, 0xd0, 0xff, 0xff}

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

	dragging     bool
	lastX, lastY int // cursor position at the previous Update while dragging

	boxing       bool    // the left button is held after a press on the map
	boxX0, boxY0 float64 // where the press was, px
	boxX1, boxY1 float64 // the cursor now, px

	clickedAt uint64 // Update count at the last click while picking a destination
}

// boxed reports whether the held left button has dragged a selection box.
func (m *systemMap) boxed() bool {
	min := boxMin * m.g.scale
	return m.boxing && (math.Abs(m.boxX1-m.boxX0) > min || math.Abs(m.boxY1-m.boxY0) > min)
}

func newSystemMap(g *Game) *systemMap {
	return &systemMap{g: g}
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
		if b.Kind.IsBelt() || b.System != m.g.system {
			continue
		}
		moon := b.Parent != sim.NoBody && w.Bodies[b.Parent].Kind != sim.KindStar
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

// belts returns the belts of the shown system, in body ID order.
func (m *systemMap) belts() []*sim.Body {
	var bs []*sim.Body
	for i := range m.g.world.Bodies {
		if b := &m.g.world.Bodies[i]; b.Kind.IsBelt() && b.System == m.g.system {
			bs = append(bs, b)
		}
	}
	return bs
}

// beltRing is belt b as drawn on screen: a band around the system center at
// least one pixel wide.
func (m *systemMap) beltRing(b *sim.Body) ring {
	c := &m.cam
	x, y := c.WorldToScreen(0, 0)
	return ring{x, y, b.Orbit.A / c.Zoom, math.Max(b.BeltWidth/c.Zoom, m.g.scale) / 2}
}

func (m *systemMap) Update() error {
	c, w, g := &m.cam, m.g.world, m.g
	main := g.frame.main
	c.CX, c.CY = main.X+main.W/2, main.Y+main.H/2
	if c.Zoom == 0 && main.W > 0 {
		// Start with the home world's orbit (elsewhere the warp limit)
		// filling a third of the view.
		r := w.WarpLimit(g.system)
		if g.system == w.HomeSystem() {
			r = w.Bodies[w.Home].Orbit.A
		}
		c.Zoom = 6 * r / math.Min(main.W, main.H)
	}

	cx, cy := ebiten.CursorPosition()
	sx, sy := g.in.X, g.in.Y
	overDetails := g.frame.overlay && g.selected != sim.NoBody && g.frame.details.Contains(sx, sy)
	if g.picking && g.updates-m.clickedAt <= doubleClickUpdates {
		overDetails = false // the first click of a double click may have opened the panel over the body
	}
	mouseIn := main.Contains(sx, sy) && !overDetails

	if _, wy := ebiten.Wheel(); wy != 0 && mouseIn {
		if g.settings.Controls.InvertZoom {
			wy = -wy
		}
		g.zoomAt(c, math.Pow(zoomStep, -wy))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		c.ZoomAt(c.CX, c.CY, 1/zoomStep)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		c.ZoomAt(c.CX, c.CY, zoomStep)
	}

	drag := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	drag = drag && (m.dragging || mouseIn)
	if drag && m.dragging && (cx != m.lastX || cy != m.lastY) {
		c.Pan(float64(cx-m.lastX)*g.dpr, float64(cy-m.lastY)*g.dpr)
	}
	m.dragging, m.lastX, m.lastY = drag, cx, cy

	// Click selects a ship or body; Ctrl or Shift+click adds or removes a
	// ship; a left drag selects the ships in its box (with either: adds them).
	add := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyShift)
	if g.picking {
		id := m.bodyAt(sx, sy)
		if id != sim.NoBody && mouseIn {
			g.itemTip = g.pickTip(w.Bodies[id].Name, g.system)
		}
		if g.in.Pressed && mouseIn {
			double := id != sim.NoBody && id == g.selected && g.updates-m.clickedAt <= doubleClickUpdates
			g.selected, m.clickedAt = id, g.updates // the ships stay selected
			if double {
				g.pickBody(id)
			}
		}
	} else if g.in.Pressed && mouseIn {
		m.boxing, m.boxX0, m.boxY0 = true, sx, sy
		if id := m.shipAt(sx, sy, 8*g.scale); id != 0 {
			g.setShips(pickShips(nil, g.selectedShips(), g.ship, id, add, false))
			g.selected = sim.NoBody
		} else if !add {
			g.selected, g.ship, g.ships = m.bodyAt(sx, sy), 0, nil
		}
	}
	m.boxX1, m.boxY1 = sx, sy
	if m.boxing && !g.in.Held {
		if ids := shipsInBox(m.shipViews(), m.boxX0, m.boxY0, m.boxX1, m.boxY1); m.boxed() && len(ids) > 0 {
			if add {
				sel := g.selectedShips()
				for _, id := range ids {
					if !slices.Contains(sel, id) {
						sel = append(sel, id)
					}
				}
				ids = sel
			}
			g.setShips(ids)
			g.selected = sim.NoBody
		}
		m.boxing = false
	}

	if !ebiten.IsKeyPressed(ebiten.KeyControl) && !g.typing {
		m.handleKeys()
	}
	// The camera follows the selected body; panning only moves it while
	// nothing in this system is selected. While a destination is picked it
	// stays put, or the second click of a double click would miss.
	if !g.picking && follows(w, g.system, g.selected) {
		c.X, c.Y = m.focus(g.selected)
	}
	return nil
}

// bodyAt returns the body drawn at (x, y), else the belt there, or sim.NoBody.
func (m *systemMap) bodyAt(x, y float64) sim.BodyID {
	vs, bs, near := m.views(), m.belts(), 6*m.g.scale
	ts := make([]target, len(vs))
	for i, v := range vs {
		ts[i] = target{v.x, v.y, v.r}
	}
	if i := hitTest(ts, x, y, near); i >= 0 {
		return vs[i].id
	}
	rs := make([]ring, len(bs))
	for i, b := range bs {
		rs[i] = m.beltRing(b)
	}
	if i := ringHit(rs, x, y, near); i >= 0 {
		return bs[i].ID
	}
	return sim.NoBody
}

// follows reports whether the system map shown for system centers on
// body sel: any selected body or belt of that system.
func follows(w *sim.World, system sim.SystemID, sel sim.BodyID) bool {
	return sel != sim.NoBody && w.Bodies[sel].System == system
}

// focus is where the camera centers on body id: its position, or for a belt,
// its parent's.
func (m *systemMap) focus(id sim.BodyID) (x, y float64) {
	w := m.g.world
	if b := &w.Bodies[id]; b.Kind.IsBelt() && b.Parent != sim.NoBody {
		id = b.Parent
	}
	return w.BodyPosition(id, w.Time)
}

func (m *systemMap) handleKeys() {
	c, w := &m.cam, m.g.world
	if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		id := m.g.selected
		if id == sim.NoBody && m.g.system == w.HomeSystem() {
			id = w.Home
		}
		c.X, c.Y = 0, 0
		if id != sim.NoBody {
			c.X, c.Y = m.focus(id)
		}
	}
	step := panKeySpeed * m.g.scale * m.g.settings.Controls.PanSpeed
	dx, dy := m.g.edgePan()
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
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if b.System != m.g.system {
			continue
		}
		if b.Kind.IsBelt() {
			r := m.beltRing(b)
			vector.StrokeCircle(dst, float32(r.x), float32(r.y), float32(r.r), float32(2*r.half), colorBelt, true)
			if b.ID == m.g.selected {
				for _, e := range []float64{r.r - r.half, r.r + r.half} {
					vector.StrokeCircle(dst, float32(r.x), float32(r.y), float32(e), float32(1.5*scale), colorSelection, true)
				}
			}
		} else if shown[b.ID] && b.Parent != sim.NoBody {
			m.drawOrbit(dst, b)
		}
	}
	for _, v := range vs {
		vector.FillCircle(dst, float32(v.x), float32(v.y), float32(v.r), bodyColor(w, v.id), true)
		if v.id == m.g.selected {
			vector.StrokeCircle(dst, float32(v.x), float32(v.y), float32(v.r+4*scale), float32(1.5*scale), colorSelection, true)
		}
	}

	m.drawShips(dst)
	if m.boxed() {
		x0, y0 := float32(min(m.boxX0, m.boxX1)), float32(min(m.boxY0, m.boxY1))
		vector.StrokeRect(dst, x0, y0, float32(math.Abs(m.boxX1-m.boxX0)), float32(math.Abs(m.boxY1-m.boxY0)),
			float32(m.g.scale), colorSelection, false)
	}
	m.drawFleets(dst, vs)

	// Labels: selected body first, then in ID order (star, planets, moons).
	order := make([]view, 0, len(vs))
	for _, v := range vs {
		if v.id == m.g.selected {
			order = append(order, v)
		}
	}
	for _, v := range vs {
		if v.id != m.g.selected {
			order = append(order, v)
		}
	}
	size := labelSize * scale
	rs := make([]rect, len(order))
	for i, v := range order {
		tw, th := ui.MeasureText(w.Bodies[v.id].Name, m.g.p.Fonts.Regular, size)
		rs[i] = rect{v.x + v.r + 3*scale, v.y - th/2, tw, th}
	}
	for i, ok := range placeLabels(rs) {
		if ok {
			ui.DrawText(dst, w.Bodies[order[i].id].Name, m.g.p.Fonts.Regular, rs[i].x, rs[i].y, size, colorLabel)
		}
	}
}

// drawOrbit draws the orbit ellipse of b around its parent's current position.
func (m *systemMap) drawOrbit(dst *ebiten.Image, b *sim.Body) {
	w, c := m.g.world, &m.cam
	o := b.Orbit
	px, py := w.BodyPosition(b.Parent, w.Time)
	sinW, cosW := math.Sincos(o.ArgPeriapsis)
	semiMinor := o.A * math.Sqrt(1-o.E*o.E)
	at := func(e float64) (float64, float64) {
		sinE, cosE := math.Sincos(e)
		ox, oy := o.A*(cosE-o.E), semiMinor*sinE
		return c.WorldToScreen(px+ox*cosW-oy*sinW, py+ox*sinW+oy*cosW)
	}
	var path vector.Path
	lastX, lastY := math.NaN(), math.NaN()
	for _, s := range curveSegments(at, m.g.frame.main, 0.5*m.g.scale) {
		if s[0] != lastX || s[1] != lastY {
			path.MoveTo(float32(s[0]), float32(s[1]))
		}
		path.LineTo(float32(s[2]), float32(s[3]))
		lastX, lastY = s[2], s[3]
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(colorOrbit)
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(m.g.scale)}, op)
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
