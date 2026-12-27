package gen

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// Options are the galaxy settings of a new game.
type Options struct {
	Systems       int // number of star systems
	Shape         sim.GalaxyShape
	Density       sim.Density
	Abundance     sim.Abundance // life.abundance
	Civilizations int           // life.civilizations
	MaxLevel      int           // life.max_alien_level, 4 to 7
	Era           sim.Era       // galaxy.age and galaxy.metallicity
	Home          HomeQuality   // start.home
	Sol           bool          // start.system = sol
}

// DefaultOptions are the galaxy settings' defaults (docs/settings.md).
func DefaultOptions() Options {
	return Options{Systems: 300, Shape: sim.ShapeDisk, Density: sim.NormalDensity, Civilizations: 4, MaxLevel: 7}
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
		s := GenerateStar(seed, i, opt.Era)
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

// Civilization placement (docs/design/life.md#where-life-appears).
const (
	minCivDistance = 15 // ly from the home system
	maxClaims      = 5  // systems an interstellar civilization holds besides its home
)

// qualifiesAsHost reports whether a system may host a civilization.
func qualifiesAsHost(s *sim.StarSummary, age float64) bool {
	return s.Stage == sim.MainSequence && s.Class >= sim.ClassG && s.Mass >= 0.3*sim.SolarMass && age > 3
}

// civilizations picks host systems and makes their polities. IDs start at 1.
func civilizations(seed uint64, systems []sim.System, home int, opt Options) []sim.Polity {
	r := rand.New(rand.NewPCG(seed, galaxyStream+1))
	var hosts []int
	for i := range systems {
		s := GenerateStar(seed, i, opt.Era)
		if i != home && systems[i].Companion == nil && qualifiesAsHost(&systems[i].Star, s.Age) &&
			dist(systems, i, home) >= minCivDistance {
			hosts = append(hosts, i)
		}
	}
	r.Shuffle(len(hosts), func(a, b int) { hosts[a], hosts[b] = hosts[b], hosts[a] })
	hosts = hosts[:min(len(hosts), opt.Civilizations)]
	taken := map[int]bool{home: true}
	for _, h := range hosts {
		taken[h] = true
	}
	var ps []sim.Polity
	for _, h := range hosts {
		level := 4 + r.IntN(max(opt.MaxLevel, 4)-3)
		sp := species(r)
		sp.Limit = limitFor(r, level)
		if level >= 6 { // they reached space, which takes some patience and curiosity
			for _, i := range []int{sim.Sociality, sim.Horizon, sim.Expansion} {
				sp.Psych[i] = max(sp.Psych[i], -1)
			}
		}
		p := sim.Polity{ID: sim.PolityID(len(ps) + 1), Name: sp.Name + " " + []string{"Clans", "Realm", "Union", "Concord", "Dominion"}[r.IntN(5)],
			Species: sp, Level: level, HomeSystem: sim.SystemID(h), Home: sim.NoBody,
			Systems: []sim.SystemID{sim.SystemID(h)}, Faction: factionFor(&sp), Stability: uniform(r, 50, 90)}
		switch level {
		case 4:
			p.Population, p.TechLead = int64(logUniform(r, 1e6, 1e8)), -500
		case 5:
			p.Population, p.TechLead = int64(logUniform(r, 5e8, 5e9)), -100
		case 6:
			p.Population, p.TechLead = int64(logUniform(r, 2e9, 1e10)), -20
		default:
			p.Population = int64(logUniform(r, 5e9, 3e10))
			p.TechLead = logUniform(r, 1, 300) - 10 // slightly behind to far ahead
			for range 1 + r.IntN(maxClaims) {
				best, bestD := -1, math.Inf(1)
				for i := range systems {
					if d := dist(systems, i, h); !taken[i] && d < bestD {
						best, bestD = i, d
					}
				}
				if best >= 0 {
					taken[best] = true
					p.Systems = append(p.Systems, sim.SystemID(best))
				}
			}
		}
		ps = append(ps, p)
	}
	return ps
}

func dist(systems []sim.System, a, b int) float64 {
	return math.Hypot(systems[a].X-systems[b].X, systems[a].Y-systems[b].Y)
}

// ecologies are ancestral niches and how they shift psychology traits
// (sociality, hierarchy, risk, xenophobia, horizon, expansion).
var ecologies = []struct {
	name  string
	shift [sim.NumPsych]int
}{
	{"pack hunters", [sim.NumPsych]int{1, 1, 1, 0, 0, 1}},
	{"herd grazers", [sim.NumPsych]int{1, 0, -1, 1, 0, 0}},
	{"solitary ambush predators", [sim.NumPsych]int{-2, 0, 0, 1, 1, 0}},
	{"colonial filter feeders", [sim.NumPsych]int{2, 1, -1, 0, 1, -1}},
	{"foraging omnivores", [sim.NumPsych]int{0, 0, 0, -1, 0, 0}},
	{"burrowing scavengers", [sim.NumPsych]int{0, 0, -1, 1, 1, -1}},
}

// species draws a sapient species: name, ecology, traits and description.
func species(r *rand.Rand) sim.Species {
	syl := []string{"ka", "th", "ru", "ven", "sho", "ix", "ael", "mor", "qu", "zan", "oth", "li", "dra", "ush", "ne", "tor"}
	name := ""
	for range 2 + r.IntN(2) {
		name += syl[r.IntN(len(syl))]
	}
	name = strings.ToUpper(name[:1]) + name[1:]
	e := ecologies[r.IntN(len(ecologies))]
	sp := sim.Species{Name: name, Ecology: e.name}
	for i := range sp.Psych {
		sp.Psych[i] = min(max(e.shift[i]+int(math.Round(0.8*r.NormFloat64())), -2), 2)
	}
	limbs := []int{2, 4, 6, 8}[pick(r, []float64{2, 4, 2, 1})]
	sense := []string{"sight", "sound", "smell", "electric fields"}[pick(r, []float64{5, 3, 2, 1})]
	sp.Description = fmt.Sprintf("The %s descend from %s. They are %d-limbed and sense the world mainly by %s.",
		name, e.name, limbs, sense)
	return sp
}

// limits are what may keep a species from ever reaching space on its own: it
// lacks resources, a means to process them, or a trait it takes (human).
var limits = []string{
	"they live under water, where nothing burns and no metal is smelted",
	"they have no limbs fine enough to build machines",
	"their world has no metals within reach",
	"they keep no records, so what one learns dies with them",
}

// limitFor returns what limits a species whose civilization is at level, or "".
func limitFor(r *rand.Rand, level int) string {
	if level != 4 || r.IntN(2) == 0 { // industry takes all of that
		return ""
	}
	return limits[r.IntN(len(limits))]
}

// factionFor picks the faction in power in a polity from its species' traits.
func factionFor(sp *sim.Species) sim.Faction {
	ps := sp.Psych
	switch {
	case ps[sim.Hierarchy] >= 1 || ps[sim.Risk] >= 1:
		return sim.Militarists
	case ps[sim.Xenophobia] >= 2 || ps[sim.Horizon] >= 1:
		return sim.Moralists
	}
	return sim.Populists
}
