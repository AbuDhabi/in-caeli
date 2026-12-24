package sim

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

// Power returns the power (W) of the modules of a ship of stats st with
// known technologies, also on ships already built: what they use, what
// nuclear reactors make anywhere, and what solar reactors make in Earth's
// starlight.
func (w *World) Power(st *ClassStats) (use, nuclear, solar float64) {
	return st.PowerUse * w.Modifier(ModPowerUse), st.Reactor * w.Modifier(ModReactor), st.Solar * w.Modifier(ModSolar)
}

// ShipPower returns the share of its power use that ship s's reactors cover
// where it is, 0 to 1. Its survey instruments, fuel scoops, construction and
// von Neumann modules, weapons and defenses work at that share.
func (w *World) ShipPower(s *Ship) float64 {
	use, nuclear, solar := w.Power(&s.Stats)
	if use == 0 {
		return 1
	}
	return min(1, (nuclear+solar*w.Starlight(s.Body))/use)
}
