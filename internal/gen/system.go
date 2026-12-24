package gen

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

const gyr = 1e9 * sim.JulianYear // s

// system is a generated star system in solar units, before conversion to sim bodies.
type system struct {
	star      Star
	companion *Star
	sep       float64  // AU, companion separation
	planets   []planet // sorted by a
	moons     []planet // parent indexes into planets
	belts     []planet
}

// generate runs the per-system pipeline. home applies the home system
// rules; forced replaces the star with a home star and drops any companion.
// civ is the level of a civilization whose home world is forced here, or 0.
func generate(seed uint64, index int, home, forced bool, ab sim.Abundance, civ int, era sim.Era, q HomeQuality) system {
	var sys system
	if forced {
		sys.star = homeStar(newRand(seed, index, stepStar), era)
	} else {
		sys.star = GenerateStar(seed, index, era)
		sys.companion, sys.sep = companion(seed, index, &sys.star)
	}
	s := &sys.star
	rp := newRand(seed, index, stepPlanets)
	sys.planets = limitPlanets(generatePlanets(rp, s), sys.sep)
	if home || civ >= 4 {
		sys.planets = forceHome(rp, s, sys.planets, q)
	}
	if home {
		sys.planets = forceGiant(rp, s, sys.planets)
	}
	if civ >= 4 {
		for i := range sys.planets {
			if p := &sys.planets[i]; p.forced {
				p.biosphere = civ
				p.life = &sim.Life{Solvent: "water", Description: "Home of a sapient species."}
			}
		}
	}
	rd := newRand(seed, index, stepDetails)
	for i := range sys.planets {
		details(rd, &sys.planets[i], s, sys.planets[i].a)
	}
	sys.moons = generateMoons(newRand(seed, index, stepMoons), s, sys.planets)
	lifeStep(newRand(seed, index, stepLife), &sys, ab)
	switch s.Stage {
	case sim.MainSequence, sim.Giant, sim.WhiteDwarf:
		sys.belts = generateBelts(s, sys.planets)
	}
	return sys
}

func init() {
	sim.GenerateSystem = func(w *sim.World, id sim.SystemID) []sim.Body {
		civ, desc := 0, ""
		for _, p := range w.Polities {
			if p.Level >= 4 && p.HomeSystem == id {
				civ, desc = p.Level, "Home of the "+p.Species.Name+". "+p.Species.Description
			}
		}
		sys := generate(w.Seed, int(id), false, false, w.Abundance, civ, w.Era, HomeEarthlike)
		bs := sys.bodies(w.Seed, int(id))
		for i := range bs {
			if civ > 0 && bs[i].Biosphere == civ {
				bs[i].Life.Description = desc
			}
		}
		addRichness(w.Seed, int(id), bs, sim.NoBody)
		return bs
	}
}

// NewWorld creates a world: the galaxy, the home system and the home colony.
func NewWorld(seed uint64, opt Options) *sim.World {
	systems, home, forced := galaxy(seed, opt)
	w := &sim.World{Seed: seed, Home: sim.NoBody, Systems: systems, Abundance: opt.Abundance, Era: opt.Era}
	w.Polities = civilizations(seed, systems, home, opt)
	var sys system
	if opt.Sol {
		sys = solSystem()
	} else {
		sys = generate(seed, home, true, forced, opt.Abundance, 0, opt.Era, opt.Home)
	}
	if forced || opt.Sol {
		hs := &w.Systems[home]
		hs.Star, hs.Companion, hs.Separation = summary(&sys.star), nil, 0
	}
	w.Bodies = sys.bodies(seed, home)
	if opt.Sol {
		nameSol(w, home)
	}
	for i := range w.Bodies {
		w.Bodies[i].System = sim.SystemID(home)
	}
	// Another planet may have complex life too, so life does not tell which
	// one is home. Planets come right after the star.
	w.Home = sim.BodyID(1 + slices.IndexFunc(sys.planets, func(p planet) bool { return p.forced }))
	addRichness(seed, home, w.Bodies, w.Home)
	hs := &w.Systems[home]
	hs.Generated, hs.FirstBody, hs.NumBodies, hs.Visited = true, 0, len(w.Bodies), true
	w.FoundHomeColony()
	w.Observe()
	return w
}

// addRichness runs the resources step for every body of system index. The
// home world is typical.
func addRichness(seed uint64, index int, bs []sim.Body, home sim.BodyID) {
	r := newRand(seed, index, stepResources)
	for i := range bs {
		b := &bs[i]
		if b.Richness = richness(r, b.Kind); b.ID == home {
			b.Richness = 1
		}
	}
}

// bodies converts the system to sim bodies in SI units: the star, then
// planets, then moons, then belts. The index in the slice is the body ID.
func (sys *system) bodies(seed uint64, index int) []sim.Body {
	r := newRand(seed, index, stepFinish)
	name := systemName(r)
	s := &sys.star
	star := sim.Body{
		ID: 0, Name: name, Kind: sim.KindStar, Parent: sim.NoBody,
		Mass: s.Mass * sim.SolarMass, Radius: s.Radius * sim.SolarRadius, Temperature: s.Temperature,
		Star: &sim.Star{
			Stage: s.Stage, Class: s.Class, Subclass: s.Subclass,
			Luminosity: s.Luminosity * sim.SolarLuminosity,
			Age:        s.Age * gyr, Lifetime: s.Lifetime * gyr, Metallicity: s.FeH,
			ProgenitorMass: s.ProgenitorMass * sim.SolarMass,
		},
	}
	bs := []sim.Body{star}
	starGM := sim.SolarGM * s.Mass
	ids := make([]sim.BodyID, len(sys.planets))
	for i := range sys.planets {
		ids[i] = sim.BodyID(len(bs))
		pname := fmt.Sprintf("%s %c", name, 'b'+i)
		bs = append(bs, sys.planets[i].body(r, ids[i], 0, pname, starGM))
	}
	count := make([]int, len(sys.planets))
	for i := range sys.moons {
		m := &sys.moons[i]
		p := &bs[ids[m.parent]]
		count[m.parent]++
		mname := fmt.Sprintf("%s %s", p.Name, roman(count[m.parent]))
		bs = append(bs, m.body(r, sim.BodyID(len(bs)), p.ID, mname, sim.G*p.Mass))
	}
	for i := range sys.belts {
		b := &sys.belts[i]
		bname := name + " asteroid belt"
		if b.kind == sim.KindCometBelt {
			bname = name + " comet belt"
		}
		bs = append(bs, b.body(r, sim.BodyID(len(bs)), 0, bname, starGM))
	}
	if c := sys.companion; c != nil {
		// The companion orbits the primary; planets orbit the primary only.
		bs = append(bs, sim.Body{
			ID: sim.BodyID(len(bs)), Name: name + " B", Kind: sim.KindStar, Parent: 0,
			Mass: c.Mass * sim.SolarMass, Radius: c.Radius * sim.SolarRadius, Temperature: c.Temperature,
			Orbit: sim.Orbit{A: sys.sep * sim.AU, E: math.Min(rayleigh(r, 0.3), 0.8), GM: sim.SolarGM * (s.Mass + c.Mass),
				ArgPeriapsis: uniform(r, 0, 2*math.Pi), MeanAnomaly0: uniform(r, 0, 2*math.Pi)},
			Star: &sim.Star{Stage: c.Stage, Class: c.Class, Subclass: c.Subclass, Luminosity: c.Luminosity * sim.SolarLuminosity,
				Age: c.Age * gyr, Lifetime: c.Lifetime * gyr, Metallicity: c.FeH},
		})
	}
	return bs
}

func (p *planet) body(r *rand.Rand, id, parent sim.BodyID, name string, gm float64) sim.Body {
	return sim.Body{
		ID: id, Name: name, Kind: p.kind, Parent: parent,
		Mass: p.mass * sim.EarthMass, Radius: p.radius * sim.EarthRadius,
		Orbit: sim.Orbit{
			A: p.a * sim.AU, E: p.e, GM: gm,
			ArgPeriapsis: uniform(r, 0, 2*math.Pi), MeanAnomaly0: uniform(r, 0, 2*math.Pi),
		},
		Temperature: p.temperature, Atmosphere: p.atm, Pressure: p.pressure * sim.StandardAtmosphere,
		Composition: p.comp, Hydrosphere: p.hydro, Water: p.water, Oxygen: p.oxygen, TidallyLocked: p.locked, MagneticField: p.field(),
		Habitability: p.hab, Biosphere: p.biosphere, Life: p.life, Anomaly: p.anomaly, BeltWidth: p.beltWidth * sim.AU,
	}
}

var romans = []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X",
	"XI", "XII", "XIII", "XIV", "XV", "XVI", "XVII", "XVIII", "XIX", "XX"}

// roman returns n (1 to 20) as a Roman numeral.
func roman(n int) string { return romans[n-1] }
