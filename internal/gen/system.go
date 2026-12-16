package gen

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

const gyr = 1e9 * sim.JulianYear // s

// system is a generated star system in solar units, before conversion to sim bodies.
type system struct {
	star    Star
	planets []planet // sorted by a
	moons   []planet // parent indexes into planets
	belts   []planet
}

// generate runs the per-system pipeline. home applies the home system rules.
func generate(seed uint64, index int, home bool) system {
	var sys system
	if home {
		sys.star = homeStar(newRand(seed, index, stepStar))
	} else {
		sys.star = GenerateStar(seed, index)
	}
	s := &sys.star
	// TODO(M7): companion stars (stepCompanion).
	rp := newRand(seed, index, stepPlanets)
	sys.planets = generatePlanets(rp, s)
	if home {
		sys.planets = forceHome(rp, s, sys.planets)
	}
	rd := newRand(seed, index, stepDetails)
	for i := range sys.planets {
		details(rd, &sys.planets[i], s, sys.planets[i].a)
	}
	sys.moons = generateMoons(newRand(seed, index, stepMoons), s, sys.planets)
	switch s.Stage {
	case sim.MainSequence, sim.Giant, sim.WhiteDwarf:
		sys.belts = generateBelts(s, sys.planets)
	}
	return sys
}

// NewWorld creates a world whose home system is system index 0.
// TODO(M7): the galaxy-level pass picks the home system.
func NewWorld(seed uint64) *sim.World {
	w := &sim.World{Seed: seed, Home: sim.NoBody}
	sys := generate(seed, 0, true)
	w.Bodies = sys.bodies(seed, 0)
	for _, b := range w.Bodies {
		if b.Biosphere == 3 && b.Parent == 0 {
			w.Home = b.ID
		}
	}
	addDeposits(seed, 0, w.Bodies, w.Home)
	w.FoundHomeColony()
	return w
}

// addDeposits runs the resources step for every body of system index.
func addDeposits(seed uint64, index int, bs []sim.Body, home sim.BodyID) {
	r := newRand(seed, index, stepResources)
	for i := range bs {
		b := &bs[i]
		mass := b.Mass / sim.EarthMass
		if b.ID == home {
			b.Deposits = homeDeposits(r, mass)
		} else {
			b.Deposits = deposits(r, b, mass)
		}
	}
}

var catalogs = []string{"HD", "HIP", "Gliese", "GJ", "Wolf", "Ross", "LHS", "Lacaille", "Struve", "BD"}

// bodies converts the system to sim bodies in SI units: the star, then
// planets, then moons, then belts. The index in the slice is the body ID.
func (sys *system) bodies(seed uint64, index int) []sim.Body {
	r := newRand(seed, index, stepFinish)
	name := fmt.Sprintf("%s %d", catalogs[r.IntN(len(catalogs))], 100+r.IntN(99900))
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
		Composition: p.comp, Hydrosphere: p.hydro, OceanCover: p.ocean, TidallyLocked: p.locked,
		Habitability: p.hab, Biosphere: p.biosphere, BeltWidth: p.beltWidth * sim.AU,
	}
}

var romans = []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X",
	"XI", "XII", "XIII", "XIV", "XV", "XVI", "XVII", "XVIII", "XIX", "XX"}

// roman returns n (1 to 20) as a Roman numeral.
func roman(n int) string { return romans[n-1] }
