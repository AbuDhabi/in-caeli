package gen

import (
	"math"
	"math/rand/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// Star is a generated star in solar units.
type Star struct {
	Stage       sim.StarStage
	Class       sim.StarClass // main sequence and giants
	Subclass    int
	Mass        float64 // M☉
	Luminosity  float64 // L☉
	Radius      float64 // R☉
	Temperature float64 // K
	Age         float64 // Gyr
	Lifetime    float64 // main-sequence lifetime, Gyr; of the progenitor for evolved stars
	FeH         float64 // [Fe/H], dex
	// Progenitor is the main-sequence star an evolved star was. Planets form
	// around it. Zero for other stages.
	ProgenitorMass       float64 // M☉
	ProgenitorLuminosity float64 // L☉
}

// formation returns the luminosity (L☉), mass (M☉) and class that planets formed around.
func (s *Star) formation() (l, m float64, c sim.StarClass) {
	if s.ProgenitorMass > 0 {
		p := mainSequence(s.ProgenitorMass)
		return p.Luminosity, p.Mass, p.Class
	}
	return s.Luminosity, s.Mass, s.Class
}

// Stage shares at galaxy.age = normal; see stageWeights for the others.
var stageShares = [...]float64{
	sim.MainSequence: 0.884,
	sim.WhiteDwarf:   0.06,
	sim.BrownDwarf:   0.05,
	sim.Giant:        0.005,
	sim.NeutronStar:  0.0008,
	sim.BlackHole:    0.0002,
}

type classInfo struct {
	minM, maxM float64 // M☉
	minT, maxT float64 // K
	share      float64 // of main-sequence stars
}

var classes = [...]classInfo{
	sim.ClassO: {16, 100, 30000, 50000, 0.0001},
	sim.ClassB: {2.1, 16, 10000, 30000, 0.001},
	sim.ClassA: {1.4, 2.1, 7500, 10000, 0.006},
	sim.ClassF: {1.04, 1.4, 6000, 7500, 0.03},
	sim.ClassG: {0.8, 1.04, 5200, 6000, 0.075},
	sim.ClassK: {0.45, 0.8, 3700, 5200, 0.1279},
	sim.ClassM: {0.08, 0.45, 2400, 3700, 0.76},
}

// tempAnchors maps main-sequence mass (M☉) to temperature (K); interpolate in log-log.
var tempAnchors = [][2]float64{
	{0.08, 2400}, {0.45, 3700}, {0.8, 5200}, {1.0, 5772}, {1.04, 6000},
	{1.4, 7500}, {2.1, 10000}, {16, 30000}, {100, 50000},
}

const sunTemperature = 5772 // K

// mainSequence returns the main-sequence values that follow from mass (M☉).
// Age and metallicity are left zero.
func mainSequence(m float64) Star {
	s := Star{Stage: sim.MainSequence, Mass: m}
	s.Temperature = msTemperature(m)
	switch {
	case m < 0.43:
		s.Luminosity = 0.23 * math.Pow(m, 2.3)
	case m < 2:
		s.Luminosity = math.Pow(m, 4)
	default:
		s.Luminosity = math.Min(1.4*math.Pow(m, 3.5), 1e6)
	}
	s.Radius = radiusFrom(s.Luminosity, s.Temperature)
	s.Class = classFromTemperature(s.Temperature)
	s.Subclass = subclass(s.Class, s.Temperature)
	s.Lifetime = 10 * m / s.Luminosity
	return s
}

func msTemperature(m float64) float64 {
	a := tempAnchors
	i := 1
	for i < len(a)-1 && m > a[i][0] {
		i++
	}
	lo, hi := a[i-1], a[i]
	f := (math.Log(m) - math.Log(lo[0])) / (math.Log(hi[0]) - math.Log(lo[0]))
	return math.Exp(math.Log(lo[1]) + f*(math.Log(hi[1])-math.Log(lo[1])))
}

// radiusFrom returns the radius (R☉) of a star with luminosity l (L☉) and temperature t (K).
func radiusFrom(l, t float64) float64 {
	x := t / sunTemperature
	return math.Sqrt(l) / (x * x)
}

func classFromMass(m float64) sim.StarClass {
	for c := sim.ClassO; c < sim.ClassM; c++ {
		if m >= classes[c].minM {
			return c
		}
	}
	return sim.ClassM
}

func classFromTemperature(t float64) sim.StarClass {
	for c := sim.ClassO; c < sim.ClassM; c++ {
		if t >= classes[c].minT {
			return c
		}
	}
	return sim.ClassM
}

func subclass(c sim.StarClass, t float64) int {
	ci := classes[c]
	return min(max(int(10*(ci.maxT-t)/(ci.maxT-ci.minT)), 0), 9)
}

// White dwarf shares and the factor on O, B and A shares per galaxy.age
// (docs/design/galaxy.md#stage). Main sequence and M take up the difference.
var (
	whiteDwarfShares = [sim.NumGalaxyAges]float64{0.06, 0.03, 0.10}
	massiveFactors   = [sim.NumGalaxyAges]float64{1, 2, 0.5}
	fehShifts        = [sim.NumMetallicities]float64{0, -0.3, 0.2} // dex
)

// stageWeights returns the stage shares for galaxy age a.
func stageWeights(a sim.GalaxyAge) []float64 {
	w := stageShares
	w[sim.MainSequence] += w[sim.WhiteDwarf] - whiteDwarfShares[a]
	w[sim.WhiteDwarf] = whiteDwarfShares[a]
	return w[:]
}

// classWeights returns the main-sequence class shares for galaxy age a.
func classWeights(a sim.GalaxyAge) []float64 {
	w := make([]float64, len(classes))
	moved := 0.0
	for i, c := range classes {
		w[i] = c.share
		if sim.StarClass(i) <= sim.ClassA {
			w[i] *= massiveFactors[a]
			moved += w[i] - c.share
		}
	}
	w[sim.ClassM] -= moved
	return w
}

// GenerateStar runs the star step for system index.
func GenerateStar(seed uint64, index int, era sim.Era) Star {
	r := newRand(seed, index, stepStar)
	stage := sim.StarStage(pick(r, stageWeights(era.Age)))
	var s Star
	switch stage {
	case sim.MainSequence:
		c := classes[pick(r, classWeights(era.Age))]
		s = mainSequence(logUniform(r, c.minM, c.maxM))
		s.Age = uniform(r, math.Min(0.1, 0.5*s.Lifetime), math.Min(12, 0.95*s.Lifetime))
	case sim.Giant, sim.WhiteDwarf:
		p := mainSequence(logUniform(r, 1, 8))
		s = Star{Stage: stage, ProgenitorMass: p.Mass, ProgenitorLuminosity: p.Luminosity, Lifetime: p.Lifetime}
		if stage == sim.Giant {
			s.Mass = p.Mass
			s.Luminosity = logUniform(r, 100, 1000)
			s.Temperature = uniform(r, 3500, 5200)
			s.Radius = radiusFrom(s.Luminosity, s.Temperature)
			s.Class = classFromTemperature(s.Temperature)
			s.Subclass = subclass(s.Class, s.Temperature)
		} else {
			s.Mass = uniform(r, 0.5, 0.8)
			s.Luminosity = logUniform(r, 1e-4, 1e-2)
			s.Radius = 0.012
			s.Temperature = sunTemperature * math.Pow(s.Luminosity/(s.Radius*s.Radius), 0.25)
		}
		s.Age = uniform(r, p.Lifetime, 12)
	case sim.BrownDwarf:
		s = Star{Stage: stage, Mass: logUniform(r, 0.013, 0.08)}
		s.Temperature = uniform(r, 500, 2400)
		s.Luminosity = logUniform(r, 1e-6, 1e-4)
		s.Radius = radiusFrom(s.Luminosity, s.Temperature)
		s.Age = uniform(r, 0.1, 12)
	case sim.NeutronStar:
		s = Star{Stage: stage, Mass: 1.4, Radius: 12e3 / sim.SolarRadius, Age: uniform(r, 0.1, 12)}
	case sim.BlackHole:
		s = Star{Stage: stage, Mass: logUniform(r, 5, 20), Age: uniform(r, 0.1, 12)}
		s.Radius = 2 * sim.SolarGM * s.Mass / (sim.SpeedOfLight * sim.SpeedOfLight) / sim.SolarRadius
	}
	s.FeH = r.NormFloat64()*0.2 + fehShifts[era.Metal]
	return s
}

// homeStar runs the star step for the home system: a G or K main-sequence
// star aged 3 to 8 Gyr.
func homeStar(r *rand.Rand, era sim.Era) Star {
	c := sim.ClassG
	if pick(r, []float64{classes[sim.ClassG].share, classes[sim.ClassK].share}) == 1 {
		c = sim.ClassK
	}
	s := mainSequence(logUniform(r, classes[c].minM, classes[c].maxM))
	s.Age = uniform(r, 3, 8)
	s.FeH = r.NormFloat64()*0.2 + fehShifts[era.Metal]
	return s
}
