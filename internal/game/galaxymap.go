package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

var (
	colorVisited = color.RGBA{0x50, 0x60, 0x80, 0xff}
	colorWarp    = color.RGBA{0x6a, 0x5c, 0x30, 0xff}
	colorAlien   = color.RGBA{0xc0, 0x50, 0xd0, 0xff}
)

// doubleClickUpdates is how many Updates apart two clicks still count as a
// double click (0.4 s).
const doubleClickUpdates = 24

// galaxyMap (F2) shows the detected star systems and ships in warp. Its
// camera works in light-years.
type galaxyMap struct {
	g            *Game
	cam          Camera
	dragging     bool
	lastX, lastY int
	frame        int           // Updates so far
	lastClick    int           // frame of the last click on a system
	labels       []galaxyLabel // Draw's reused label buffer
	sprites      map[circleKey]*ebiten.Image

	// The list subview (galaxylist.go).
	list      bool // the list shows instead of the map
	filter    listFilter
	focused   bool // the text filter has keyboard focus
	rows      []treeRow
	scroll    int // rows scrolled past at the top
	collapsed map[sim.SystemID]bool
	lastRow   treeRow // the row clicked last, for double clicks
}

// starRadius returns the drawn radius of a system's star, px before scale:
// 1.5 px for the dimmest stars to 6 px for the brightest.
func starRadius(s *sim.System) float64 {
	l := math.Log10(max(s.Star.Luminosity/sim.SolarLuminosity, 1e-5))
	return min(max(2.5+0.7*l, 1.5), 6)
}

func starColor(s *sim.StarSummary) color.RGBA {
	switch s.Stage {
	case sim.MainSequence, sim.Giant:
		return classColors[s.Class]
	case sim.BrownDwarf:
		return color.RGBA{0x8a, 0x4b, 0x3a, 0xff}
	case sim.BlackHole:
		return color.RGBA{0x50, 0x50, 0x60, 0xff}
	}
	return color.RGBA{0xee, 0xf4, 0xff, 0xff}
}

func (m *galaxyMap) Update() error {
	c, g, w := &m.cam, m.g, m.g.world
	m.frame++
	main := g.frame.main
	c.CX, c.CY = main.X+main.W/2, main.Y+main.H/2
	if c.Zoom == 0 && main.W > 0 {
		edge := 0.0
		for _, s := range w.Systems {
			edge = max(edge, math.Hypot(s.X, s.Y))
		}
		c.Zoom = 2.1 * max(edge, 10) / math.Min(main.W, main.H)
	}
	sx, sy := g.in.X, g.in.Y
	mouseIn := main.Contains(sx, sy) && !(g.frame.overlay && g.frame.details.Contains(sx, sy))
	its := m.listItems()
	if !m.focused && g.listKey() {
		m.toggleList()
	} else {
		g.updateItems(its)
	}
	if m.list {
		m.updateList(mouseIn)
		return nil
	}
	m.focused = false
	mouseIn = mouseIn && !its[0].r.Contains(sx, sy)
	if _, wy := ebiten.Wheel(); wy != 0 && mouseIn {
		if g.settings.Controls.InvertZoom {
			wy = -wy
		}
		g.zoomAt(c, math.Pow(zoomStep, -wy))
	}
	cx, cy := ebiten.CursorPosition()
	drag := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	drag = drag && (m.dragging || mouseIn)
	if drag && m.dragging {
		c.Pan(float64(cx-m.lastX)*g.dpr, float64(cy-m.lastY)*g.dpr)
	}
	m.dragging, m.lastX, m.lastY = drag, cx, cy
	if dx, dy := g.edgePan(); dx != 0 || dy != 0 {
		c.Pan(dx, dy)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		c.X, c.Y = w.GalaxyPosition(w.HomeSystem())
	}

	if g.picking {
		if id := m.systemAt(sx, sy); id >= 0 && mouseIn {
			g.itemTip = g.pickTip(w.Systems[id].Name, id)
			if g.in.Pressed {
				g.pickSystem(id, ebiten.IsKeyPressed(ebiten.KeyControl))
			}
		}
	} else if g.in.Pressed && mouseIn {
		prev := g.star
		g.star = m.systemAt(sx, sy)
		if g.star >= 0 {
			if g.star == prev && m.frame-m.lastClick <= doubleClickUpdates {
				g.openSystem(g.star)
			}
			m.lastClick = m.frame
		}
	}
	return nil
}

// systemAt returns the detected system drawn at (x, y), or -1.
func (m *galaxyMap) systemAt(x, y float64) sim.SystemID {
	var ts []target
	var ids []sim.SystemID
	for i := range m.g.world.Systems {
		s := &m.g.world.Systems[i]
		if !s.Detected {
			continue
		}
		sx, sy := m.cam.WorldToScreen(s.X, s.Y)
		ts = append(ts, target{sx, sy, starRadius(s) * m.g.scale})
		ids = append(ids, s.ID)
	}
	if i := hitTest(ts, x, y, 6*m.g.scale); i >= 0 {
		return ids[i]
	}
	return -1
}

// openSystem shows system id on the system map.
func (g *Game) openSystem(id sim.SystemID) {
	w := g.world
	if !w.Systems[id].Visited {
		g.notify(w.Systems[id].Name + " has not been explored. Send a ship with a warp drive.")
		return
	}
	g.system, g.selected, g.current = id, sim.NoBody, navSystem
	if m, ok := g.screens[navSystem].(*systemMap); ok {
		m.cam.Zoom, m.cam.X, m.cam.Y = 0, 0, 0
	}
}

func (m *galaxyMap) Draw(dst *ebiten.Image) {
	c, g, w := &m.cam, m.g, m.g.world
	if m.list {
		m.drawList(dst)
		g.drawItems(dst, m.listItems())
		return
	}
	if c.Zoom == 0 {
		return
	}
	scale := g.scale
	owned := map[sim.SystemID]bool{}
	for i := range w.Colonies {
		if w.Colonies[i].Ours() {
			owned[w.SystemOf(w.Colonies[i].Body)] = true
		}
	}
	size := labelSize * scale
	// Shapes first, labels after: a text draw between vector fills breaks
	// Ebitengine's batching of the fills (11 FPS with 2000 systems).
	labels := m.labels[:0]
	for i := range w.Systems {
		s := &w.Systems[i]
		if !s.Detected {
			continue
		}
		x, y := c.WorldToScreen(s.X, s.Y)
		if !g.frame.main.Contains(x, y) {
			continue
		}
		r := starRadius(s) * scale
		m.circle(dst, x, y, r, 0, starColor(&s.Star))
		if pol := w.PolityAt(s.ID); pol != nil && pol.Contact != sim.NoContact {
			m.circle(dst, x, y, r+5*scale, 1.5*scale, colorAlien)
		}
		switch {
		case owned[s.ID]:
			m.circle(dst, x, y, r+3*scale, 1.5*scale, colorHome)
		case s.Visited:
			m.circle(dst, x, y, r+3*scale, scale, colorVisited)
		}
		if s.ID == g.star {
			m.circle(dst, x, y, r+6*scale, 1.5*scale, colorSelection)
		}
		// Names only when zoomed in enough, and always for owned systems.
		if owned[s.ID] || s.ID == g.star || c.Zoom < 0.15/scale {
			labels = append(labels, galaxyLabel{s.Name, x + r + 3*scale, y - size/2})
		}
	}
	// Ships in warp at their last known positions, with course lines.
	for i := range w.Ships {
		sh, age := w.KnownShip(&w.Ships[i])
		t := w.Time - age
		p := w.ShipPlace(sh, t)
		if !p.Warp {
			continue
		}
		x, y := c.WorldToScreen(p.GX, p.GY)
		f := sh.Trip.FTL
		tx, ty := c.WorldToScreen(f.ToX, f.ToY)
		vector.StrokeLine(dst, float32(x), float32(y), float32(tx), float32(ty), float32(scale), colorWarp, true)
		var tri vector.Path
		s := 4 * float32(scale)
		tri.MoveTo(float32(x), float32(y)-s)
		tri.LineTo(float32(x)+s, float32(y)+s)
		tri.LineTo(float32(x)-s, float32(y)+s)
		tri.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(colorShip)
		vector.FillPath(dst, &tri, &vector.FillOptions{}, op)
	}
	for _, l := range labels {
		ui.DrawText(dst, l.text, g.p.Fonts.Regular, l.x, l.y, size, colorLabel)
	}
	m.labels = labels
	g.drawItems(dst, m.listItems())
}

// circleKey names a cached circle sprite: radius and stroke width in px,
// rounded to quarter pixels; width 0 is a filled disc.
type circleKey struct{ r, w float64 }

// circle draws a disc (w = 0) or ring of radius r px centered at x, y. The
// circles are white sprites made once per size and tinted, so thousands of
// stars draw in one batch; vector fills cost about 4 ms per 1000 circles.
func (m *galaxyMap) circle(dst *ebiten.Image, x, y, r, w float64, clr color.RGBA) {
	k := circleKey{math.Round(r*4) / 4, math.Round(w*4) / 4}
	img := m.sprites[k]
	if img == nil {
		if m.sprites == nil {
			m.sprites = map[circleKey]*ebiten.Image{}
		}
		size := int(math.Ceil(2*(k.r+k.w))) + 4
		img = ebiten.NewImage(size, size)
		c := float32(size) / 2
		if k.w == 0 {
			vector.FillCircle(img, c, c, float32(k.r), color.White, true)
		} else {
			vector.StrokeCircle(img, c, c, float32(k.r), float32(k.w), color.White, true)
		}
		m.sprites[k] = img
	}
	half := float64(img.Bounds().Dx()) / 2
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(x-half, y-half)
	op.ColorScale.ScaleWithColor(clr)
	dst.DrawImage(img, &op)
}

// galaxyLabel is a system name to draw after the shapes.
type galaxyLabel struct {
	text string
	x, y float64
}

// systemDetails returns the plain-text summary of a system on the galaxy map.
func systemDetails(w *sim.World, id sim.SystemID) string {
	s := &w.Systems[id]
	var sb strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&sb, format+"\n", args...) }
	line("%s", s.Name)
	st := sim.Star{Stage: s.Star.Stage, Class: s.Star.Class, Subclass: s.Star.Subclass}
	line("star, %s", st.Spectral(s.Star.Temperature))
	line("Luminosity  %.3g solar", s.Star.Luminosity/sim.SolarLuminosity)
	if s.Companion != nil && s.Resolved {
		line("Companion   %.2f M☉ at %.3g AU", s.Companion.Mass/sim.SolarMass, s.Separation/sim.AU)
	}
	line("Distance    %.1f ly from home", w.SystemDistance(id, w.HomeSystem()))
	if pol := w.PolityAt(id); pol != nil && pol.Contact != sim.NoContact {
		line("Held by     %s", pol.Name)
	}
	switch {
	case s.Visited:
		line("Explored    %d bodies", s.NumBodies)
	default:
		line("Unexplored")
	}
	line("")
	line("Double click to open the system map.")
	return sb.String()
}
