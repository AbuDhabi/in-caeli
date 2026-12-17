package gen

import (
	"math"
	"math/rand/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// details runs the planet details step for p: temperature, atmosphere,
// hydrosphere, tidal locking, habitability. s is the current star and a the
// distance to it (AU); for moons, their planet's distance.
func details(r *rand.Rand, p *planet, s *Star, a float64) {
	if p.forced {
		return
	}
	albedo := 0.3
	switch p.kind {
	case sim.KindIcyWorld:
		albedo = 0.6
	case sim.KindGasGiant:
		albedo = 0.35
	}
	teq := 278 * math.Pow(s.Luminosity*(1-albedo), 0.25) / math.Sqrt(a)

	switch p.kind {
	case sim.KindSubNeptune, sim.KindIceGiant, sim.KindGasGiant:
		p.atm, p.pressure, p.comp = sim.AtmCrushing, 1000, "H₂-He"
	case sim.KindIcyWorld:
		if p.mass >= 0.01 && !p.scorched {
			p.pressure, p.comp = math.Pow(10, uniform(r, -4, 0.3)), "N₂-CH₄"
		}
	default: // rocky, super-Earth, dwarf planet
		if p.mass >= 0.1 && !p.scorched {
			p.pressure = math.Pow(10, uniform(r, -2, 2)) * p.mass
			if teq > 600 && p.mass < 1 {
				p.pressure /= 100 // a hot small world loses most of its air
			}
			p.comp = "N₂-CO₂"
			if teq > 320 {
				p.comp = "CO₂"
			}
		}
	}
	if p.atm != sim.AtmCrushing {
		p.atm = sim.PressureClass(p.pressure)
		if p.atm == sim.AtmNone {
			p.pressure, p.comp = 0, ""
		}
	}

	p.temperature = teq
	if !p.kind.IsGiant() && p.kind != sim.KindSubNeptune {
		p.temperature += sim.Greenhouse[p.atm]
	}

	switch {
	case p.scorched || p.kind.IsGiant() || p.kind == sim.KindSubNeptune:
	case p.kind == sim.KindIcyWorld:
		p.hydro = sim.HydroIce
	case p.atm >= sim.AtmThin && p.temperature >= 273 && p.temperature <= 373:
		p.hydro, p.ocean = sim.HydroOceans, uniform(r, 0.05, 1)
	case p.temperature < 273 && r.Float64() < 0.5:
		p.hydro = sim.HydroIce
	}

	if s.Stage == sim.MainSequence && s.Class == sim.ClassM && a < 0.3 {
		p.locked = true
	}
	p.hab = habitability(p)
}

// field reports whether p has a natural magnetic field.
func (p *planet) field() bool {
	return sim.NaturalField(p.kind, p.mass*sim.EarthMass, p.parent >= 0, p.locked)
}

// habitability scores a body for humans, 0 to 100. 70 or more: outdoors.
// 30 to 69: breathing gear or sealed towns. Below 30: habitats only.
func habitability(p *planet) int {
	return sim.Habitability(p.kind, p.mass/(p.radius*p.radius), p.temperature, p.pressure, p.hydro, p.ocean, p.comp, p.field())
}
