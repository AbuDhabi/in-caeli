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
	frame        int // Updates so far
	lastClick    int // frame of the last click on a system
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
	if _, wy := ebiten.Wheel(); wy != 0 && mouseIn {
		if g.settings.Controls.InvertZoom {
			wy = -wy
		}
		c.ZoomAt(sx, sy, math.Pow(zoomStep, -wy))
	}
	cx, cy := ebiten.CursorPosition()
	drag := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
	drag = drag && (m.dragging || mouseIn)
	if drag && m.dragging {
		c.Pan(float64(cx-m.lastX)*g.dpr, float64(cy-m.lastY)*g.dpr)
	}
	m.dragging, m.lastX, m.lastY = drag, cx, cy
	if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		c.X, c.Y = w.GalaxyPosition(w.HomeSystem())
	}

	if g.in.Pressed && mouseIn {
		var ts []target
		var ids []sim.SystemID
		for i := range w.Systems {
			s := &w.Systems[i]
			if !s.Detected {
				continue
			}
			x, y := c.WorldToScreen(s.X, s.Y)
			ts = append(ts, target{x, y, starRadius(s) * g.scale})
			ids = append(ids, s.ID)
		}
		prev := g.star
		g.star = -1
		if i := hitTest(ts, sx, sy, 6*g.scale); i >= 0 {
			g.star = ids[i]
			if g.star == prev && m.frame-m.lastClick <= doubleClickUpdates {
				g.openSystem(g.star)
			}
			m.lastClick = m.frame
		}
	}
	return nil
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
		m.cam.Zoom, m.cam.X, m.cam.Y, m.follow = 0, 0, 0, false
	}
}

func (m *galaxyMap) Draw(dst *ebiten.Image) {
	c, g, w := &m.cam, m.g, m.g.world
	if c.Zoom == 0 {
		return
	}
	scale := g.scale
	owned := map[sim.SystemID]bool{}
	for i := range w.Colonies {
		if w.Colonies[i].Owner == 0 {
			owned[w.SystemOf(w.Colonies[i].Body)] = true
		}
	}
	size := labelSize * scale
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
		vector.FillCircle(dst, float32(x), float32(y), float32(r), starColor(&s.Star), true)
		if pol := w.PolityAt(s.ID); pol != nil && pol.Contact != sim.NoContact {
			vector.StrokeCircle(dst, float32(x), float32(y), float32(r+5*scale), float32(1.5*scale), colorAlien, true)
		}
		switch {
		case owned[s.ID]:
			vector.StrokeCircle(dst, float32(x), float32(y), float32(r+3*scale), float32(1.5*scale), colorHome, true)
		case s.Visited:
			vector.StrokeCircle(dst, float32(x), float32(y), float32(r+3*scale), float32(scale), colorVisited, true)
		}
		if s.ID == g.star {
			vector.StrokeCircle(dst, float32(x), float32(y), float32(r+6*scale), float32(1.5*scale), colorSelection, true)
		}
		// Names only when zoomed in enough, and always for owned systems.
		if owned[s.ID] || s.ID == g.star || c.Zoom < 0.15/scale {
			ui.DrawText(dst, s.Name, g.p.Fonts.Regular, x+r+3*scale, y-size/2, size, colorLabel)
		}
	}
	// Ships in warp at their last known positions, with course lines.
	for i := range w.Ships {
		sh := &w.Ships[i]
		t := w.Time - w.ShipReportAge(sh)
		p := w.ShipPlace(sh, t)
		if !p.Warp {
			continue
		}
		x, y := c.WorldToScreen(p.GX, p.GY)
		f := sh.Trip.FTL
		tx, ty := c.WorldToScreen(f.ToX, f.ToY)
		vector.StrokeLine(dst, float32(x), float32(y), float32(tx), float32(ty), float32(scale), colorWarp, true)
		vector.FillCircle(dst, float32(x), float32(y), float32(3*scale), colorShip, true)
	}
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
		line("Companion   %.2f solar masses at %.3g AU", s.Companion.Mass/sim.SolarMass, s.Separation/sim.AU)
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
