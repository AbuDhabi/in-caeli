package sim

import "slices"

// Starlight returns the starlight at body id relative to Earth's: the
// star's luminosity over the square of the distance, both in solar units.
// A moon takes its planet's distance; a body without a star (or a ship
// between the stars, NoBody) has none.
func (w *World) Starlight(id BodyID) float64 {
	s, d := w.sun(id)
	if s == nil {
		return 0
	}
	return s.Luminosity / SolarLuminosity / (d * d)
}

// sun returns the star body id orbits and the distance to it, AU, or nil.
// A moon takes its planet's.
func (w *World) sun(id BodyID) (*Star, float64) {
	if id < 0 || int(id) >= len(w.Bodies) {
		return nil, 0 // between the stars
	}
	b := &w.Bodies[id]
	for b.Parent != NoBody && w.Bodies[b.Parent].Kind != KindStar {
		b = &w.Bodies[b.Parent]
	}
	if b.Parent == NoBody || b.Orbit.A == 0 {
		return nil, 0
	}
	return w.Bodies[b.Parent].Star, b.Orbit.A / AU
}

// ShipPower returns the share of its power use that ship s's reactors and
// solar arrays cover where it is, 0 to 1. Its instruments, skimmers,
// refineries and weapons work at that share.
func (w *World) ShipPower(s *Ship) float64 {
	st := &s.Stats
	if st.PowerUse == 0 {
		return 1
	}
	return min(1, (st.Reactor+st.Solar*w.Starlight(s.Body))/st.PowerUse)
}

// fitPower adds the best known reactor until the class's power covers its
// use: better components may need more of it.
func (w *World) fitPower(c *ShipClass) {
	r := CompFissionReactor
	if w.ComponentAvailable(CompFusionReactor) {
		r = CompFusionReactor
	}
	for st := c.Stats(); st.Reactor+st.Solar < st.PowerUse; st = c.Stats() {
		if i := slices.IndexFunc(c.Parts, func(p Part) bool { return p.Component == r }); i >= 0 {
			c.Parts[i].Count++
		} else {
			c.Parts = append(c.Parts, Part{r, 1})
		}
	}
}
