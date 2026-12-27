package game

import (
	"image/color"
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

// shipView is a ship as drawn on the system map, at its last known position.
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
	scale := float32(m.g.scale)
	sel := m.g.selectedShips()
	for _, v := range m.shipViews() {
		x, y := float32(v.x), float32(v.y)
		if v.tx != v.x || v.ty != v.y {
			vector.StrokeLine(dst, x, y, float32(v.tx), float32(v.ty), scale, colorTrip, true)
		}
		var p vector.Path
		s := 4 * scale
		p.MoveTo(x, y-s)
		p.LineTo(x+s, y+s)
		p.LineTo(x-s, y+s)
		p.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(colorShip)
		vector.FillPath(dst, &p, &vector.FillOptions{}, op)
		if slices.Contains(sel, v.id) {
			vector.StrokeCircle(dst, x, y+s/3, 3*s, 1.5*scale, colorSelection, true)
		}
	}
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
