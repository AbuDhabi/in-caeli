package gen

import (
	"math"
	"math/rand/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

const earthRadiusAU = 4.2588e-5 // AU per R⊕

// hillLimit returns 1/3 of the Hill radius (AU) of planet p around a star of mass m (M☉).
func hillLimit(p *planet, m float64) float64 {
	const earthMassSolar = 3.003e-6 // M☉ per M⊕
	return p.a * math.Cbrt(p.mass*earthMassSolar/(3*m)) / 3
}

// generateMoons runs the moons part of the moons-and-belts step. Moons of
// planet i have parent i; their a is the distance to the planet in AU.
func generateMoons(r *rand.Rand, s *Star, ps []planet) []planet {
	frost := s.zones().frost
	var moons []planet
	for i := range ps {
		p := &ps[i]
		var n int
		maxMass := 0.02
		switch p.kind {
		case sim.KindGasGiant, sim.KindIceGiant:
			n, maxMass = 2+r.IntN(19), 0.03
		case sim.KindRocky, sim.KindSuperEarth, sim.KindSubNeptune:
			n = r.IntN(3)
		}
		lo := 3 * p.radius * earthRadiusAU
		hi := hillLimit(p, s.Mass) / 1.05 // room for the moon's eccentricity
		if n == 0 || hi <= lo*minSpacing {
			continue
		}
		var ms []planet
		for rejected := 0; len(ms) < n && rejected < 50; {
			a := logUniform(r, lo, hi)
			if !spaced(a, ms) {
				rejected++
				continue
			}
			m := planet{kind: sim.KindRocky, a: a, e: math.Min(rayleigh(r, 0.01), 0.05), parent: i, locked: true}
			m.mass = logUniform(r, 1e-6, maxMass)
			m.radius = rockyRadius(m.mass)
			if p.a > frost {
				m.kind, m.radius = sim.KindIcyWorld, 1.1*m.radius
			}
			ms = append(ms, m)
		}
		fixCrossings(ms)
		for j := range ms {
			m := &ms[j]
			details(r, m, s, p.a)
			m.locked = true
			if m.kind == sim.KindIcyWorld && p.kind.IsGiant() && m.mass >= 0.005 && m.a < 30*p.radius*earthRadiusAU {
				m.hydro = sim.HydroSubsurface // tidal heating
			}
		}
		moons = append(moons, ms...)
	}
	return moons
}

// generateBelts places an asteroid belt inside the innermost giant beyond
// the frost line, if there is room, and a comet belt beyond the outermost
// planet. ps must be sorted by a.
// TODO(M5): notable belt members as separate bodies.
func generateBelts(s *Star, ps []planet) []planet {
	z := s.zones()
	var belts []planet
	belt := func(k sim.BodyKind, inner, outer float64) {
		belts = append(belts, planet{kind: k, a: (inner + outer) / 2, beltWidth: outer - inner, parent: -1})
	}
	for i := range ps {
		g := &ps[i]
		if !g.kind.IsGiant() || g.a < z.frost {
			continue
		}
		outer := g.a * (1 - g.e) / 1.3
		inner := math.Max(z.inner, outer/1.6)
		if i > 0 {
			inner = math.Max(inner, ps[i-1].a*(1+ps[i-1].e)*1.3)
		}
		if inner < outer*0.9 {
			belt(sim.KindAsteroidBelt, inner, outer)
		}
		break
	}
	start := z.frost * 3
	if len(ps) > 0 {
		last := &ps[len(ps)-1]
		start = math.Max(start, last.a*(1+last.e)*1.5)
	}
	belt(sim.KindCometBelt, start, start*2)
	return belts
}
