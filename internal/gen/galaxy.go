package gen

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// Options are the galaxy settings of a new game.
type Options struct {
	Systems   int // number of star systems
	Shape     sim.GalaxyShape
	Density   sim.Density
	Abundance sim.Abundance // life.abundance
}

// DefaultOptions are the galaxy settings' defaults (docs/settings.md).
func DefaultOptions() Options {
	return Options{Systems: 300, Shape: sim.ShapeDisk, Density: sim.NormalDensity}
}

// galaxyStream is the RNG stream of the galaxy level, apart from every
// system's streams (index<<8 | step).
const galaxyStream = 1 << 63

// minSystemDistance is the closest two systems may be, ly.
const minSystemDistance = 1

// layout places n systems, ly. For a uniform disk the mean nearest-neighbor
// distance is 0.5/sqrt(density), so the area is 4·n·spacing²; the other
// shapes are packed denser in places and get a larger radius.
func layout(r *rand.Rand, opt Options) [][2]float64 {
	n, sp := opt.Systems, opt.Density.Spacing()
	R := math.Sqrt(4 * float64(n) * sp * sp / math.Pi)
	var draw func() (float64, float64)
	polar := func(rad, ang float64) (float64, float64) { return rad * math.Cos(ang), rad * math.Sin(ang) }
	switch opt.Shape {
	case sim.ShapeSpiral:
		R *= 1.4
		arms := 2 + r.IntN(3)
		pitch := math.Tan(uniform(r, 0.2, 0.35)) // tangent of the pitch angle
		draw = func() (float64, float64) {
			if r.Float64() < 0.2 { // central bulge
				return polar(R*0.2*math.Sqrt(r.Float64()), uniform(r, 0, 2*math.Pi))
			}
			rad := R * uniform(r, 0.1, 1)
			ang := float64(r.IntN(arms))*2*math.Pi/float64(arms) + math.Log(rad/(0.1*R))/pitch
			return polar(rad*(1+0.08*r.NormFloat64()), ang+0.25*r.NormFloat64())
		}
	case sim.ShapeCluster:
		R *= 1.6
		k := 3 + r.IntN(4)
		centers := make([][2]float64, k)
		for i := range centers {
			centers[i][0], centers[i][1] = polar(0.65*R*math.Sqrt(r.Float64()), uniform(r, 0, 2*math.Pi))
		}
		draw = func() (float64, float64) {
			c := centers[r.IntN(k)]
			return c[0] + R/5*r.NormFloat64(), c[1] + R/5*r.NormFloat64()
		}
	case sim.ShapeRing:
		R = math.Sqrt(4 * float64(n) * sp * sp / (0.51 * math.Pi))
		draw = func() (float64, float64) { return polar(R*math.Sqrt(uniform(r, 0.49, 1)), uniform(r, 0, 2*math.Pi)) }
	default:
		draw = func() (float64, float64) {
			// Uniform disk with a soft edge.
			return polar(R*math.Sqrt(r.Float64())*(1+0.05*math.Abs(r.NormFloat64())), uniform(r, 0, 2*math.Pi))
		}
	}
	ps := make([][2]float64, 0, n)
	// ponytail: O(n²) distance check; fine up to the 2000-system maximum.
	for len(ps) < n {
		x, y := draw()
		ok := true
		for _, p := range ps {
			if math.Hypot(p[0]-x, p[1]-y) < minSystemDistance {
				ok = false
				break
			}
		}
		if ok {
			ps = append(ps, [2]float64{x, y})
		}
	}
	return ps
}

// companion runs the companion step for star s of system index: maybe a
// main-sequence companion and its separation (AU).
func companion(seed uint64, index int, s *Star) (*Star, float64) {
	r := newRand(seed, index, stepCompanion)
	var chance float64
	switch {
	case s.Stage != sim.MainSequence:
		return nil, 0
	case s.Class == sim.ClassM:
		chance = 0.25
	case s.Class == sim.ClassK:
		chance = 0.35
	case s.Class == sim.ClassG:
		chance = 0.45
	default:
		chance = 0.6
	}
	if r.Float64() >= chance {
		return nil, 0
	}
	c := mainSequence(uniform(r, max(0.08, 0.1*s.Mass), s.Mass))
	c.Age, c.FeH = s.Age, s.FeH
	return &c, logUniform(r, 0.05, 5000)
}

// limitPlanets applies a companion at separation sep (AU): close binaries
// keep circumbinary planets beyond 3·sep, wide ones keep planets inside
// sep/3.
func limitPlanets(ps []planet, sep float64) []planet {
	if sep == 0 {
		return ps
	}
	out := ps[:0]
	for _, p := range ps {
		if (sep < 5 && p.a > 3*sep) || (sep >= 5 && p.a*(1+p.e) < sep/3) {
			out = append(out, p)
		}
	}
	return out
}

func summary(s *Star) sim.StarSummary {
	return sim.StarSummary{Stage: s.Stage, Class: s.Class, Subclass: s.Subclass, Mass: s.Mass * sim.SolarMass,
		Luminosity: s.Luminosity * sim.SolarLuminosity, Temperature: s.Temperature}
}

// qualifiesAsHome reports whether a system may be the home system
// (docs/design/galaxy.md#home-system).
func qualifiesAsHome(s *Star, c *Star, sep float64) bool {
	return s.Stage == sim.MainSequence && (s.Class == sim.ClassG || s.Class == sim.ClassK) &&
		s.Age >= 3 && s.Age <= 8 && (c == nil || sep >= 50)
}

// galaxy runs the galaxy level: layout, stars and companions for every
// system, and the home system. forced reports that the home star had to be
// replaced.
func galaxy(seed uint64, opt Options) (systems []sim.System, home int, forced bool) {
	r := rand.New(rand.NewPCG(seed, galaxyStream))
	ps := layout(r, opt)
	systems = make([]sim.System, len(ps))
	edge := 0.0
	for _, p := range ps {
		edge = max(edge, math.Hypot(p[0], p[1]))
	}
	var candidates []int
	closest, closestD := 0, math.Inf(1)
	for i, p := range ps {
		s := GenerateStar(seed, i)
		c, sep := companion(seed, i, &s)
		sys := sim.System{ID: sim.SystemID(i), Name: systemName(newRand(seed, i, stepFinish)), X: p[0], Y: p[1], Star: summary(&s)}
		if c != nil {
			cs := summary(c)
			sys.Companion, sys.Separation = &cs, sep*sim.AU
		}
		systems[i] = sys
		rad := math.Hypot(p[0], p[1]) / edge
		if rad >= 1.0/3 && rad <= 2.0/3 && qualifiesAsHome(&s, c, sep) {
			candidates = append(candidates, i)
		}
		if d := math.Abs(rad - 0.5); d < closestD {
			closest, closestD = i, d
		}
	}
	if len(candidates) > 0 {
		return systems, candidates[r.IntN(len(candidates))], false
	}
	return systems, closest, true
}

// systemName draws a catalog name: the first draws of the finish step.
func systemName(r *rand.Rand) string {
	return fmt.Sprintf("%s %d", catalogs[r.IntN(len(catalogs))], 100+r.IntN(99900))
}

var catalogs = []string{"HD", "HIP", "Gliese", "GJ", "Wolf", "Ross", "LHS", "Lacaille", "Struve", "BD"}
