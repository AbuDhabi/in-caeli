package gen

import (
	"math"
	"math/rand/v2"
	"slices"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

const (
	minSpacing    = 1.191   // semi-major axis ratio for a period ratio of 1.3
	jupiterRadius = 11.21   // R⊕
	solarRadiusAU = 0.00465 // AU per R☉
)

// planet is a generated planet or moon in AU and Earth units.
type planet struct {
	kind   sim.BodyKind
	a, e   float64 // semi-major axis AU, eccentricity
	mass   float64 // M⊕
	radius float64 // R⊕
	parent int     // index of the parent planet for moons; -1 for planets
	forced bool    // home world: details set by forceHome, not drawn

	scorched    bool    // a giant star stripped its atmosphere and water
	temperature float64 // K
	atm         sim.Atmosphere
	pressure    float64 // atm
	comp        string
	hydro       sim.Hydrosphere
	ocean       float64 // share of the surface
	locked      bool
	hab         int
	biosphere   int
	life        *sim.Life
	anomaly     string

	beltWidth float64 // AU, belts only
}

// zones are formation zones in AU.
type zones struct {
	inner, frost, hzIn, hzOut, outer float64
}

// zonesFor returns the formation zones around a star of luminosity l (L☉) and mass m (M☉).
// Companions are applied afterwards by limitPlanets.
func zonesFor(l, m float64) zones {
	sl := math.Sqrt(l)
	return zones{
		inner: 0.03 * sl,
		frost: 2.7 * sl,
		hzIn:  math.Sqrt(l / 1.1),
		hzOut: math.Sqrt(l / 0.53),
		outer: 40 * m,
	}
}

// giantChance is the probability p that a system forms a giant planet.
func giantChance(c sim.StarClass, feh float64) float64 {
	base := 0.25 // A and hotter
	switch c {
	case sim.ClassM:
		base = 0.05
	case sim.ClassK:
		base = 0.10
	case sim.ClassG, sim.ClassF:
		base = 0.20
	}
	return math.Min(base*math.Pow(4, feh/0.3), 0.9)
}

// spaced reports whether a keeps the minimum period ratio with every planet in ps.
func spaced(a float64, ps []planet) bool {
	for _, p := range ps {
		r := a / p.a
		if r < 1 {
			r = 1 / r
		}
		if r < minSpacing {
			return false
		}
	}
	return true
}

func clearOf(p, q *planet) bool { return p.a*(1+p.e)*1.1 < q.a*(1-q.e) }

// fixCrossings sorts ps by a and reduces eccentricities until no neighbor orbits cross.
func fixCrossings(ps []planet) {
	slices.SortFunc(ps, func(p, q planet) int { return cmpFloat(p.a, q.a) })
	for i := 0; i+1 < len(ps); i++ {
		p, q := &ps[i], &ps[i+1]
		for try := 0; !clearOf(p, q); try++ {
			if try == 5 {
				p.e, q.e = 0, 0
				break
			}
			p.e /= 2
			q.e /= 2
		}
	}
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// rockyRadius returns the radius (R⊕) of a solid body of mass m (M⊕).
func rockyRadius(m float64) float64 { return math.Pow(m, 0.27) }

// generatePlanets runs the planets step: orbits and types, then the effects
// of the star's stage.
func generatePlanets(r *rand.Rand, s *Star) []planet {
	switch s.Stage {
	case sim.BlackHole:
		return nil
	case sim.NeutronStar:
		if r.Float64() >= 0.01 {
			return nil
		}
		return smallRockyPlanets(r, 1+r.IntN(3), 0.1, 1)
	case sim.BrownDwarf:
		return smallRockyPlanets(r, r.IntN(4), 0.005, 0.1)
	}

	l, m, class := s.formation()
	z := zonesFor(l, m)
	mean := 4.0
	switch {
	case class == sim.ClassM:
		mean = 3
	case class <= sim.ClassA:
		mean = 2
	}
	n := min(poisson(r, mean), 10)
	if n == 0 {
		return nil
	}

	var ps []planet
	p := giantChance(class, s.FeH)
	if r.Float64() < p {
		g := planet{kind: sim.KindGasGiant, mass: logUniform(r, 50, 4000), parent: -1}
		if class >= sim.ClassF && class <= sim.ClassK && r.Float64() < 0.05 {
			g.a = uniform(r, math.Max(0.03, z.inner), 0.1)
			g.radius = jupiterRadius * uniform(r, 0.9, 1.6)
		} else {
			g.a = z.frost * logUniform(r, 1, 3)
			g.e = math.Min(rayleigh(r, 0.05), 0.5)
			g.radius = jupiterRadius * uniform(r, 0.9, 1.2)
		}
		ps = append(ps, g)
	}

	sigma := 0.05
	if n == 1 {
		sigma = 0.2
	}
	for rejected := 0; len(ps) < n && rejected < 50; {
		a := logUniform(r, z.inner, z.outer)
		if !spaced(a, ps) {
			rejected++
			continue
		}
		q := planet{a: a, e: math.Min(rayleigh(r, sigma), 0.5), parent: -1}
		if a < z.frost {
			q.mass = logUniform(r, 0.05, 15)
			switch {
			case q.mass < 2:
				q.kind = sim.KindRocky
			case q.mass < 10 && r.Float64() < 0.5:
				q.kind = sim.KindSuperEarth
			default:
				q.kind = sim.KindSubNeptune
			}
		} else {
			switch {
			case r.Float64() < p/2:
				q.kind, q.mass = sim.KindGasGiant, logUniform(r, 50, 4000)
				q.radius = jupiterRadius * uniform(r, 0.9, 1.2)
			case r.Float64() < 0.5:
				q.kind, q.mass = sim.KindIceGiant, logUniform(r, 10, 50)
				q.radius = uniform(r, 3.5, 4.5)
			default:
				q.kind, q.mass = sim.KindIcyWorld, logUniform(r, 0.01, 2)
			}
		}
		switch q.kind {
		case sim.KindRocky, sim.KindSuperEarth:
			q.radius = rockyRadius(q.mass)
		case sim.KindSubNeptune:
			q.radius = uniform(r, 1.8, 3.5)
		case sim.KindIcyWorld:
			q.radius = 1.1 * rockyRadius(q.mass)
		}
		ps = append(ps, q)
	}
	fixCrossings(ps)

	switch s.Stage {
	case sim.Giant:
		destroy := 2 * s.Radius * solarRadiusAU
		scorch := math.Sqrt(s.Luminosity / 0.53) // outer edge of the giant's habitable zone
		ps = slices.DeleteFunc(ps, func(p planet) bool { return p.a < destroy })
		for i := range ps {
			ps[i].scorched = ps[i].a < scorch
		}
	case sim.WhiteDwarf:
		ps = slices.DeleteFunc(ps, func(p planet) bool { return p.a < s.ProgenitorMass })
		for i := range ps {
			ps[i].a *= s.ProgenitorMass / s.Mass
		}
	}
	return ps
}

// smallRockyPlanets places n small rocky planets between lo and hi AU.
func smallRockyPlanets(r *rand.Rand, n int, lo, hi float64) []planet {
	var ps []planet
	for rejected := 0; len(ps) < n && rejected < 50; {
		a := logUniform(r, lo, hi)
		if !spaced(a, ps) {
			rejected++
			continue
		}
		m := logUniform(r, 0.01, 0.5)
		k := sim.KindRocky
		if m < 0.05 {
			k = sim.KindDwarfPlanet
		}
		ps = append(ps, planet{kind: k, a: a, e: math.Min(rayleigh(r, 0.05), 0.5), mass: m, radius: rockyRadius(m), parent: -1})
	}
	fixCrossings(ps)
	return ps
}

// HomeQuality is the start.home setting. The zero value is earthlike.
type HomeQuality uint8

const (
	HomeEarthlike HomeQuality = iota
	HomeMarginal
	HomeHarsh

	NumHomeQualities
)

var homeNames = [NumHomeQualities]string{"earthlike", "marginal", "harsh"}

func (q HomeQuality) String() string { return homeNames[q] }

// homeHab is the habitability range of each home quality.
var homeHab = [NumHomeQualities][2]int{{85, 100}, {70, 84}, {70, 75}}

// forceHome places the home world in the habitable zone with the
// start.home properties of quality q (docs/settings.md#player-start),
// removing planets too close to it.
func forceHome(r *rand.Rand, s *Star, ps []planet, q HomeQuality) []planet {
	const albedo = 0.3
	var h planet
	// Draw until habitability falls in the quality's range; the draws are
	// wide enough that a few tries do.
	for range 200 {
		h = drawHome(r, q)
		if h.hab >= homeHab[q][0] && h.hab <= homeHab[q][1] {
			break
		}
	}
	// Place it at the distance that gives its surface temperature.
	teq := h.temperature - sim.Greenhouse[h.atm]
	x := 278 * math.Pow(s.Luminosity*(1-albedo), 0.25) / teq
	h.a = x * x

	ps = slices.DeleteFunc(ps, func(p planet) bool { return !spaced(h.a, []planet{p}) })
	ps = append(ps, h)
	fixCrossings(ps)
	return ps
}

// forceGiant adds a gas giant beyond the frost line if ps has no giant, so
// the home system has helium-3 to skim. Planets too close to it make way,
// except the home world.
func forceGiant(r *rand.Rand, s *Star, ps []planet) []planet {
	if slices.ContainsFunc(ps, func(p planet) bool { return p.kind.IsGiant() }) {
		return ps
	}
	g := planet{kind: sim.KindGasGiant, mass: logUniform(r, 50, 4000), parent: -1,
		e: math.Min(rayleigh(r, 0.05), 0.5), radius: jupiterRadius * uniform(r, 0.9, 1.2)}
	frost := s.zones().frost
	for range 50 {
		g.a = frost * logUniform(r, 1, 3)
		if spaced(g.a, ps) {
			break
		}
	}
	ps = slices.DeleteFunc(ps, func(p planet) bool { return !p.forced && !spaced(g.a, []planet{p}) })
	ps = append(ps, g)
	fixCrossings(ps)
	return ps
}

// drawHome draws a home world of quality q, without its distance.
func drawHome(r *rand.Rand, q HomeQuality) planet {
	h := planet{kind: sim.KindRocky, parent: -1, forced: true, biosphere: 3,
		life: &sim.Life{Solvent: "water", Compatible: true, Description: "Earth's own biosphere."}}
	h.e = math.Min(rayleigh(r, 0.02), 0.05)
	h.comp, h.hydro = "N₂-O₂", sim.HydroOceans
	switch q {
	case HomeEarthlike:
		h.mass, h.pressure, h.ocean = uniform(r, 0.7, 1.5), uniform(r, 0.7, 1.5), uniform(r, 0.5, 0.8)
		h.temperature = uniform(r, 280, 292) // inside the habitable zone
	case HomeMarginal:
		h.mass, h.ocean = uniform(r, 0.5, 2.5), uniform(r, 0.2, 0.5)
		// Near an edge of the habitable zone, with thin or thick air.
		if r.IntN(2) == 0 {
			h.temperature, h.pressure = uniform(r, 268, 278), uniform(r, 2, 3)
		} else {
			h.temperature, h.pressure = uniform(r, 298, 308), uniform(r, 0.3, 0.49)
		}
	case HomeHarsh:
		h.pressure, h.ocean, h.temperature = uniform(r, 0.7, 1.5), uniform(r, 0.05, 0.2), uniform(r, 280, 296)
		// High gravity or strong seasons.
		if r.IntN(2) == 0 {
			h.mass = uniform(r, 1.5, 2.5)
		} else {
			h.mass, h.e = uniform(r, 0.7, 1.5), uniform(r, 0.2, 0.3)
		}
	}
	h.radius = rockyRadius(h.mass)
	h.atm = sim.PressureClass(h.pressure)
	h.hab = habitability(&h)
	return h
}

// zones returns the formation zones of the star planets formed around.
func (s *Star) zones() zones {
	l, m, _ := s.formation()
	return zonesFor(l, m)
}
