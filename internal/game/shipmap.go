package game

import (
	"fmt"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

var (
	colorShip  = color.RGBA{0xe8, 0xd0, 0x70, 0xff}
	colorTrip  = color.RGBA{0x6a, 0x5c, 0x30, 0xff}
	colorEnemy = color.RGBA{0xe0, 0x40, 0x40, 0xff}
)

// shipView is a ship as drawn on a map, at its last known position.
type shipView struct {
	id     sim.ShipID
	x, y   float64 // screen position, px
	tx, ty float64 // trip end on screen, px; equal to x, y in orbit
}

// shipViews returns the ships at their last known positions.
// Ships in orbit sit in a row beside their body so they do not overlap it.
func (m *systemMap) shipViews() []shipView {
	w, c, scale := m.g.world, &m.cam, m.g.scale
	perBody := map[sim.BodyID]int{}
	vs := make([]shipView, 0, len(w.Ships))
	for i := range w.Ships {
		s, age := w.KnownShip(&w.Ships[i])
		t := w.Time - age
		p := w.ShipPlace(s, t)
		if p.Warp || p.System != m.g.system {
			continue
		}
		x, y := c.WorldToScreen(p.X, p.Y)
		v := shipView{id: s.ID, x: x, y: y, tx: x, ty: y}
		if s.Trip == nil {
			k := perBody[s.Body]
			perBody[s.Body]++
			v.x += (10 + 9*float64(k)) * scale
			v.y -= 10 * scale
			v.tx, v.ty = v.x, v.y
		} else {
			leg := s.Trip
			if f := leg.FTL; f != nil {
				leg = &f.In
				if t < f.Engage() {
					leg = &f.Out
				}
			}
			v.tx, v.ty = c.WorldToScreen(m.g.world.TripDestination(leg, t))
		}
		vs = append(vs, v)
	}
	return vs
}

// shipAt returns the ship drawn within r px of (x, y), or 0.
func (m *systemMap) shipAt(x, y, r float64) sim.ShipID {
	for _, v := range m.shipViews() {
		if dx, dy := v.x-x, v.y-y; dx*dx+dy*dy <= r*r {
			return v.id
		}
	}
	return 0
}

// shipsInBox returns the ships drawn inside the box with corners (x0, y0)
// and (x1, y1), px.
func shipsInBox(vs []shipView, x0, y0, x1, y1 float64) []sim.ShipID {
	x0, x1 = min(x0, x1), max(x0, x1)
	y0, y1 = min(y0, y1), max(y0, y1)
	var ids []sim.ShipID
	for _, v := range vs {
		if v.x >= x0 && v.x <= x1 && v.y >= y0 && v.y <= y1 {
			ids = append(ids, v.id)
		}
	}
	return ids
}

// drawShips draws trips as lines and ships as small triangles.
func (m *systemMap) drawShips(dst *ebiten.Image) {
	sel := m.g.selectedShips()
	for _, v := range m.shipViews() {
		drawShip(dst, v, m.g.scale, slices.Contains(sel, v.id))
	}
}

// drawShip draws a ship, the rest of its trip and, if it is selected, a ring.
func drawShip(dst *ebiten.Image, v shipView, scale float64, selected bool) {
	x, y, s := float32(v.x), float32(v.y), 4*float32(scale)
	if v.tx != v.x || v.ty != v.y {
		vector.StrokeLine(dst, x, y, float32(v.tx), float32(v.ty), float32(scale), colorTrip, true)
	}
	var p vector.Path
	p.MoveTo(x, y-s)
	p.LineTo(x+s, y+s)
	p.LineTo(x-s, y+s)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(colorShip)
	vector.FillPath(dst, &p, &vector.FillOptions{}, op)
	if selected {
		vector.StrokeCircle(dst, x, y+s/3, 3*s, 1.5*float32(scale), colorSelection, true)
	}
}

// shipViews returns the ships at their last known positions on the galaxy map:
// those in warp on their way, the others at one mark above their system's star.
func (m *galaxyMap) shipViews() []shipView {
	w, c, scale := m.g.world, &m.cam, m.g.scale
	vs := make([]shipView, 0, len(w.Ships))
	for i := range w.Ships {
		s, age := w.KnownShip(&w.Ships[i])
		p := w.ShipPlace(s, w.Time-age)
		x, y := c.WorldToScreen(p.GX, p.GY)
		v := shipView{id: s.ID, x: x, y: y, tx: x, ty: y}
		if p.Warp {
			v.tx, v.ty = c.WorldToScreen(s.Trip.FTL.ToX, s.Trip.FTL.ToY)
		} else {
			v.y -= (starRadius(&w.Systems[p.System]) + 14) * scale
			v.ty = v.y
		}
		vs = append(vs, v)
	}
	return vs
}

// shipsAt returns the ships drawn at the mark within r px of (x, y): all of a
// system, or those that travel together.
func shipsAt(vs []shipView, x, y, r float64) []sim.ShipID {
	i := slices.IndexFunc(vs, func(v shipView) bool { return math.Hypot(v.x-x, v.y-y) <= r })
	if i < 0 {
		return nil
	}
	return shipsInBox(vs, vs[i].x, vs[i].y, vs[i].x, vs[i].y)
}

// drawShips draws the ships, one mark for those at the same place, and returns
// labels with their number.
func (m *galaxyMap) drawShips(dst *ebiten.Image, labels []galaxyLabel) []galaxyLabel {
	scale := m.g.scale
	type mark struct {
		v             shipView
		all, selected int
	}
	var marks []mark
	at := map[[2]float64]int{} // index into marks
	sel := m.g.selectedShips()
	for _, v := range m.shipViews() {
		k := [2]float64{v.x, v.y}
		i, ok := at[k]
		if !ok {
			i = len(marks)
			at[k], marks = i, append(marks, mark{v: v})
		}
		marks[i].all++
		if slices.Contains(sel, v.id) {
			marks[i].selected++
		}
	}
	for _, k := range marks {
		drawShip(dst, k.v, scale, k.selected > 0)
		text := fmt.Sprint(k.all)
		switch {
		case k.all == 1:
			continue
		case k.selected > 0 && k.selected < k.all:
			text = fmt.Sprintf("%d of %d", k.selected, k.all)
		}
		labels = append(labels, galaxyLabel{text, k.v.x + 14*scale, k.v.y - labelSize*scale/2})
	}
	return labels
}

// selectBox is the box that a left drag on a map selects ships with.
type selectBox struct {
	on     bool    // the left button is held after a press on the map
	x0, y0 float64 // where the press was, px
	x1, y1 float64 // the cursor now, px
	seen   uint64  // Update count when the map was last updated
}

// dragged reports whether the held left button has moved far enough for a box.
func (b *selectBox) dragged(scale float64) bool {
	return b.on && max(math.Abs(b.x1-b.x0), math.Abs(b.y1-b.y0)) > boxMin*scale
}

func (b *selectBox) draw(dst *ebiten.Image, scale float64) {
	if b.dragged(scale) {
		vector.StrokeRect(dst, float32(min(b.x0, b.x1)), float32(min(b.y0, b.y1)), float32(math.Abs(b.x1-b.x0)), float32(math.Abs(b.y1-b.y0)),
			float32(scale), colorSelection, false)
	}
}

// updateBox moves box b with the cursor. When the button is let go it selects
// those of ships() inside, with add on top of the ships selected already.
func (g *Game) updateBox(b *selectBox, ships func() []shipView, add bool) {
	if g.updates-b.seen > 1 {
		b.on = false // another screen was open meanwhile
	}
	b.x1, b.y1, b.seen = g.in.X, g.in.Y, g.updates
	if !b.on || g.in.Held {
		return
	}
	if b.dragged(g.scale) {
		if ids := shipsInBox(ships(), b.x0, b.y0, b.x1, b.y1); len(ids) > 0 {
			if add {
				ids = addShips(g.selectedShips(), ids)
			}
			g.setShips(ids)
			g.selected, g.star = sim.NoBody, -1
		}
	}
	b.on = false
}

// addShips returns sel with those of ids that it lacks.
func addShips(sel, ids []sim.ShipID) []sim.ShipID {
	sel = slices.Clone(sel)
	for _, id := range ids {
		if !slices.Contains(sel, id) {
			sel = append(sel, id)
		}
	}
	return sel
}

// toggleShips returns sel with ids or, if it has all of them, without.
func toggleShips(sel, ids []sim.ShipID) []sim.ShipID {
	if all := addShips(sel, ids); len(all) > len(sel) {
		return all
	}
	return slices.DeleteFunc(slices.Clone(sel), func(id sim.ShipID) bool { return slices.Contains(ids, id) })
}

// drawFleets draws alien fleets in orbit as diamonds below their body, red for
// enemies.
func (m *systemMap) drawFleets(dst *ebiten.Image, vs []view) {
	w, scale := m.g.world, float32(m.g.scale)
	perBody := map[sim.BodyID]int{}
	for i := range w.Fleets {
		f := &w.Fleets[i]
		for _, v := range vs {
			if v.id != f.Body || w.Polities[f.Polity-1].Contact == sim.NoContact {
				continue
			}
			k := perBody[f.Body]
			perBody[f.Body]++
			x, y := float32(v.x)+(10+9*float32(k))*scale, float32(v.y)+10*scale
			s := 4 * scale
			var p vector.Path
			p.MoveTo(x, y-s)
			p.LineTo(x+s, y)
			p.LineTo(x, y+s)
			p.LineTo(x-s, y)
			p.Close()
			op := &vector.DrawPathOptions{AntiAlias: true}
			op.ColorScale.ScaleWithColor(colorAlien)
			if w.Polities[f.Polity-1].War {
				op.ColorScale.Reset()
				op.ColorScale.ScaleWithColor(colorEnemy)
			}
			vector.FillPath(dst, &p, &vector.FillOptions{}, op)
		}
	}
}
