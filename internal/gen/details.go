package gen

import (
	"math"
	"math/rand/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// details runs the planet details step for p: temperature, atmosphere,
// water, tidal locking, habitability. s is the current star and a the
// distance to it (AU); for moons, their planet's distance.
func details(r *rand.Rand, p *planet, s *Star, a float64) {
	if p.forced {
		return
	}
	light := s.Luminosity / (a * a)
	teq := sim.EquilibriumTemperature(light, 0.3)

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

	switch {
	case p.scorched || !p.kind.IsSolid():
	case p.kind == sim.KindIcyWorld:
		p.water = 1
	default:
		switch _, h := sim.SurfaceClimate(light, p.pressure, 1, 1, false); {
		case h == sim.HydroOceans:
			p.water = uniform(r, 0.05, 1)
		case h == sim.HydroIce && r.Float64() < 0.5:
			p.water = logUniform(r, 0.01, 1)
		}
	}
	if s.Stage == sim.MainSequence && s.Class == sim.ClassM && a < 0.3 {
		p.locked = true
	}
	p.climate(s, a)
}

// climate sets p's temperature, the state of its water and its habitability
// from its air, water and starlight; a is the distance to star s (AU).
func (p *planet) climate(s *Star, a float64) {
	light := s.Luminosity / (a * a)
	p.temperature, p.hydro = sim.SurfaceClimate(light, p.pressure, 1, p.water, false)
	if !p.kind.IsSolid() {
		albedo := 0.3
		if p.kind == sim.KindGasGiant {
			albedo = 0.35
		}
		p.temperature, p.hydro = sim.EquilibriumTemperature(light, albedo), sim.HydroNone
	}
	b := sim.Body{Kind: p.kind, Mass: p.mass * sim.EarthMass, Radius: p.radius * sim.EarthRadius, Temperature: p.temperature,
		Pressure: p.pressure * sim.StandardAtmosphere, Oxygen: p.oxygen, Hydrosphere: p.hydro, Water: p.water, MagneticField: p.field()}
	star := sim.Star{Stage: s.Stage, Class: s.Class, Age: s.Age * gyr}
	c := b.Conditions(sim.Humans, light, star.Activity(), false)
	p.hab = c.Habitability()
}

// field reports whether p has a natural magnetic field.
func (p *planet) field() bool {
	return sim.NaturalField(p.kind, p.mass*sim.EarthMass, p.parent >= 0, p.locked)
}

// richness draws the richness of a body of kind k: what is typical of its
// kind, give or take a quarter.
func richness(r *rand.Rand, k sim.BodyKind) float64 {
	return k.TypicalRichness() * logUniform(r, 0.8, 1.25)
}
