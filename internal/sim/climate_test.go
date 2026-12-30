package sim

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// exampleWorld returns a world with a colony on a body like the examples
// in docs/design/terraforming.md.
func exampleWorld(light, dist, g, atm, greenhouse, oxygen, water float64, field bool, class StarClass) (*World, *Colony) {
	w := &World{Bodies: []Body{
		{ID: 0, Kind: KindStar, Parent: NoBody, Star: &Star{Class: class, Luminosity: light * SolarLuminosity, Age: 5e9 * JulianYear}},
		{ID: 1, Kind: KindRocky, Parent: 0, Orbit: Orbit{A: dist * AU}, Mass: g * EarthMass, Radius: EarthRadius,
			Pressure: atm * StandardAtmosphere, Greenhouse: greenhouse - 1, Oxygen: oxygen, Water: water, MagneticField: field},
	}, Colonies: []Colony{{Body: 1}}}
	w.updateClimate(&w.Bodies[1])
	w.rateBody(&w.Bodies[1])
	return w, &w.Colonies[0]
}

// TestClimateExamples checks the table of examples in
// docs/design/terraforming.md.
func TestClimateExamples(t *testing.T) {
	const mars, venus = 1.524, 0.723
	for _, tt := range []struct {
		name                                         string
		light, dist, g, atm, greenhouse, oxygen, wet float64
		field                                        bool
		class                                        StarClass
		temp                                         float64
		hab                                          int
		strain                                       float64
	}{
		{"Earth", 1, 1, 1, 1, 1, 1, 0.71, true, ClassG, 287, 99, 1.00},
		{"Mars today", 1, mars, 0.38, 0.006, 1, 0, 0, false, ClassG, 208, 0, 1.51},
		{"Mars, 1 atm", 1, mars, 0.38, 1, 1, 0, 0, false, ClassG, 239, 4, 1.38},
		{"greenhouse 2.4", 1, mars, 0.38, 1, 2.4, 0, 0, false, ClassG, 285, 18, 1.34},
		{"40% water", 1, mars, 0.38, 1, 2.4, 0, 0.4, false, ClassG, 285, 36, 1.29},
		{"oxygen", 1, mars, 0.38, 1, 2.4, 1, 0.4, false, ClassG, 285, 89, 1.24},
		{"field", 1, mars, 0.38, 1, 2.4, 1, 0.4, true, ClassG, 285, 100, 1.21},
		{"Venus thinned", 1, venus, 0.9, 1, 1, 1, 0.5, false, ClassG, 332, 23, 1.13},
		{"Venus at 0.5", 1, venus, 0.9, 1, 0.5, 1, 0.5, false, ClassG, 316, 46, 1.11},
		{"Moon", 1, 1, 0.17, 0, 1, 0, 0, false, ClassG, 254, 0, 1.73},
		{"red dwarf", 0.02, 0.141, 1.1, 1, 1, 1, 0.6, false, ClassM, 288, 57, 1.13},
		{"red dwarf with a field", 0.02, 0.141, 1.1, 1, 1, 1, 0.6, true, ClassM, 288, 92, 1.04},
	} {
		w, c := exampleWorld(tt.light, tt.dist, tt.g, tt.atm, tt.greenhouse, tt.oxygen, tt.wet, tt.field, tt.class)
		b := &w.Bodies[1]
		if math.Abs(b.Temperature-tt.temp) > 1 || b.Habitability < tt.hab-1 || b.Habitability > tt.hab+1 ||
			math.Abs(w.HealthStrain(c)-tt.strain) > 0.011 {
			t.Errorf("%s: %.1f K, habitability %d, strain %.3f; want %g, %d, %g", tt.name,
				b.Temperature, b.Habitability, w.HealthStrain(c), tt.temp, tt.hab, tt.strain)
		}
	}
}

// A frozen world needs a push to thaw and then stays warm by itself.
func TestIceHoldsCold(t *testing.T) {
	warm, h := SurfaceClimate(1, 1, 1, 0.71, false)
	cold, f := SurfaceClimate(1, 1, 1, 0.71, true)
	if h != HydroOceans || f != HydroIce || cold >= freezing || warm < freezing {
		t.Errorf("Earth: %v at %g K; frozen: %v at %g K", h, warm, f, cold)
	}
	if temp, h := SurfaceClimate(1, 1, 1+(freezing-cold+1)/greenhouseWarm, 0.71, true); h != HydroOceans || temp <= warm {
		t.Errorf("pushed: %v at %g K", h, temp)
	}
	for _, tt := range []struct {
		atm, greenhouse, water float64
		want                   Hydrosphere
	}{{1, 1, 0, HydroNone}, {1, 7, 0.5, HydroNone}, {0.001, 80, 0.5, HydroNone}, {0, 1, 0.5, HydroIce}} {
		if _, got := SurfaceClimate(1, tt.atm, tt.greenhouse, tt.water, false); got != tt.want {
			t.Errorf("%+v: %v", tt, got)
		}
	}
}

func TestGates(t *testing.T) {
	for _, tt := range []struct {
		name     string
		g, atm   float64
		pantropy bool
		ok       bool
	}{
		{"Earth", 1, 1, false, true},
		{"0.05 g", 0.0501, 1, false, true},
		{"0.04 g", 0.04, 1, false, false},
		{"0.04 g adapted", 0.04, 1, true, true},
		{"2.6 g", 2.6, 1, false, false},
		{"2.6 g adapted", 2.6, 1, true, true},
		{"thin", 1, 0.06, false, false},
		{"thin adapted", 1, 0.06, true, true},
		{"thick", 1, 6, false, false},
		{"thick adapted", 1, 6, true, true},
	} {
		w, _ := exampleWorld(1, 1, tt.g, tt.atm, 1, 0.2, 0.7, true, ClassG)
		if tt.pantropy {
			w.learn(TechPantropy)
		}
		if c := w.Conditions(&w.Bodies[1]); (len(c.Gates) == 0) != tt.ok {
			t.Errorf("%s: gates %v", tt.name, c.Gates)
		}
	}
	for _, k := range []BodyKind{KindGasGiant, KindIceGiant, KindSubNeptune} {
		b := Body{Kind: k, Mass: EarthMass, Radius: EarthRadius, Pressure: StandardAtmosphere, Temperature: 288}
		if c := b.Conditions(Humans, 1, 1, true); c.Habitability() != 0 || len(c.Gates) != 1 {
			t.Errorf("%v: %+v", k, c)
		}
	}
}

func TestHealthStrain(t *testing.T) {
	for _, tt := range []struct {
		name string
		typ  ColonyType
		tech []TechID
		want float64
	}{
		{"surface at 0.25 g", Surface, nil, 1.3},
		{"adapted", Surface, []TechID{TechGravityAdaptation}, 1.15},
		{"habitat", StandardHabitat, nil, 1.65},
		{"habitat adapted", StandardHabitat, []TechID{TechGravityAdaptation}, 1.325},
		{"weightless habitat", StandardHabitat, []TechID{TechSpinHabitats}, 1.65},
		{"rotating habitat", RotatingHabitat, nil, 1},
		{"O'Neill cylinder", ONeillCylinder, nil, 1},
	} {
		w, c := bareColony(1e6)
		w.Bodies[0].Mass, c.Type = 0.25*EarthMass, tt.typ
		for _, id := range tt.tech {
			w.learn(id)
		}
		if got := w.HealthStrain(c); !near(got, tt.want) {
			t.Errorf("%s: %g, want %g", tt.name, got, tt.want)
		}
	}
}

// TestLivingSpace checks the room of a colony on a world where nobody can
// live in the open (human): what its ship brings and 10% more, then what the
// industry its projects leave over builds, up to what the world can hold.
func TestLivingSpace(t *testing.T) {
	for _, loaded := range []bool{true, false} {
		w := solarWorld()
		s := w.Ship(shipAtMars(w, ark))
		want := 1.1 * float64(10000+s.Stats.Crew)
		if !loaded {
			s.Colonists = 0
		}
		if err := applyNow(w, FoundColony{Ship: s.ID}); err != nil {
			t.Fatal(err)
		}
		if got := w.Colonies[1].capacity(w); !near(got, want) {
			t.Errorf("loaded %v: room for %g, want %g", loaded, got, want)
		}
	}

	w, c := bareColony(1e6)
	b := &w.Bodies[0]
	b.Habitability, c.Infrastructure = 0, 1e6
	w.startJobs(c) // more life support
	points := w.IndustryPoints(c)
	c.Queue = []BuildItem{{Type: Fortifications}}
	if w.build(c); c.Infrastructure != 1e6 {
		t.Errorf("a project took all the points, and there is room for %g", c.Infrastructure)
	}
	c.Queue[0].Progress = w.FacilityPoints(c, Fortifications) - points/4
	if w.build(c); !near(c.Infrastructure, 1e6+infraPerPoint*points*3/4) {
		t.Errorf("room for %g with three quarters of %g points", c.Infrastructure, points)
	}
	// Full of people, a world keeps all it has, up to what it can hold.
	most := c.maxPeople(w)
	c.Pops[0].Size, c.Infrastructure = int64(most), most-1
	if w.build(c); c.Infrastructure != most {
		t.Errorf("room for %g, the world holds %g", c.Infrastructure, most)
	}

	// Births fill the room and stop.
	c.Pops[0].Size, c.Infrastructure = 999_900, 1e6
	for range 24 {
		w.grow(c)
	}
	if n := c.Population(); n != 1e6 {
		t.Errorf("%d people with room for a million", n)
	}
	// A habitable world has no such limit.
	b.Habitability = 1
	if c.capacity(w) != most {
		t.Errorf("habitable: holds %g, want %g", c.capacity(w), most)
	}
	if w.grow(c); c.Population() <= 1e6 {
		t.Error("no growth past the infrastructure on a habitable world")
	}
	// Too many people when it is not habitable any more: they stay, but no
	// more are born.
	b.Habitability, c.Pops[0].Size = 0, 2e6
	if births, deaths := w.Growth(c); births != 0 || deaths > 0.02 {
		t.Errorf("crowded: births %g, deaths %g", births, deaths)
	}
	// A save from before infrastructure starts with enough for its people.
	c.Infrastructure, c.Queue = 0, nil
	if w.build(c); c.Infrastructure < 2e6 {
		t.Errorf("room for %g of 2 million", c.Infrastructure)
	}
}

// Infrastructure raises every output of a habitable world by up to a quarter,
// and decays, slowly at first and fast near its maximum. On other worlds it
// raises nothing, and what the people there use does not decay (human).
func TestInfrastructure(t *testing.T) {
	w, c := bareColony(1e9)
	b, most := &w.Bodies[0], c.maxPeople(w)
	for _, tt := range []struct {
		habitability int
		level, gain  float64
		lost         float64 // share of the maximum, a year
	}{
		{95, 0, 1, 0},
		{95, 0.4, 1.1, 0.2 * 0.4 * 0.4 * 0.4 * 0.4 * 0.4},
		{95, 1, 1.25, 0.2},
		{1, 1, 1.25, 0.2},
		{0, 1, 1, 0.2 * (1 - 1e9/most)}, // 1e9 people use some of it
		{0, 0.04, 1, 0},                 // and more than there is
	} {
		c.Infrastructure = 0
		var bare [NumJobs]float64
		b.Habitability = tt.habitability
		for j := range NumJobs {
			bare[j] = w.output(c, j)
		}
		c.Infrastructure = tt.level * most
		for j := range NumJobs {
			gain := tt.gain
			if j == JobPatronage {
				gain = 1
			}
			if got := w.output(c, j); !near(got, gain*bare[j]) {
				t.Errorf("habitability %d, level %g: %v ×%g, want ×%g", tt.habitability, tt.level, j, got/bare[j], gain)
			}
		}
		if got := w.InfrastructureLoss(c) / most; math.Abs(got-tt.lost) > 1e-12 {
			t.Errorf("habitability %d, level %g: loses %g a year, want %g", tt.habitability, tt.level, got, tt.lost)
		}
	}

	// Without industry it wears down; a habitat has none.
	b.Habitability, c.Infrastructure, c.Share[JobIndustry] = 95, most/2, 0
	if w.build(c); !near(c.Infrastructure, most/2*(1-0.2/16/daysPerYear)) {
		t.Errorf("%g of %g after a day without industry", c.Infrastructure, most/2)
	}
	c.Type, c.Share[JobIndustry], c.Infrastructure = RotatingHabitat, 0.5, 0
	if w.build(c); c.Infrastructure != 0 || w.InfrastructureGain(c) != 1 {
		t.Errorf("habitat: %g, ×%g", c.Infrastructure, w.InfrastructureGain(c))
	}
}

// The size of a world alone sets how many people it can hold.
func TestPopulationLimit(t *testing.T) {
	w, c := bareColony(1e6)
	for _, tt := range []struct{ r, want float64 }{{1, 2e10}, {0.532, 5.66e9}, {0.273, 1.49e9}} {
		w.Bodies[0].Radius, w.Bodies[0].Habitability = tt.r*EarthRadius, 50
		if got := c.capacity(w); math.Abs(got/tt.want-1) > 0.01 {
			t.Errorf("%g Earth radii: %g people, want %g", tt.r, got, tt.want)
		}
	}
	before := c.capacity(w)
	if w.learn(TechSoilEcosystems); !near(c.capacity(w), 1.25*before) {
		t.Errorf("soil ecosystems: %g people, was %g", c.capacity(w), before)
	}
	if c.Type = StandardHabitat; c.capacity(w) != 1e5 { // technology changes only worlds
		t.Errorf("habitat holds %g", c.capacity(w))
	}
}

func TestHabitabilityProblems(t *testing.T) {
	texts := func(ps []HabitabilityProblem) (s []string) {
		for _, p := range ps {
			s = append(s, p.Text)
		}
		return s
	}
	w, _ := exampleWorld(1, 1.524, 0.38, 0.006, 1, 0, 0, false, ClassG)
	ps := w.HabitabilityProblems(&w.Bodies[1])
	if len(ps) != 5 || !ps[0].Gate || ps[1].Text != "cold, 208 K" || ps[1].Gain != 0 {
		t.Errorf("Mars: %q", texts(ps))
	}
	w, _ = exampleWorld(1, 1.524, 0.38, 1, 2.4, 0, 0.4, false, ClassG) // lacks only oxygen and a field
	ps = w.HabitabilityProblems(&w.Bodies[1])
	if len(ps) != 2 || ps[0].Text != "no oxygen" || ps[0].Gain != 53 && ps[0].Gain != 54 || ps[1].Gain != 4 {
		t.Errorf("Mars without oxygen: %q %+v", texts(ps), ps)
	}
	w, _ = exampleWorld(1, 1, 1, 1, 1, 1, 0.71, true, ClassG)
	if ps := w.HabitabilityProblems(&w.Bodies[1]); len(ps) != 1 || ps[0].Text != "radiation 1%" {
		t.Errorf("Earth: %q", texts(ps))
	}
}

// Where the starlight does not allow a mild temperature, the problem says what
// is possible and counts only that much as a gain.
func TestTemperatureOutOfReach(t *testing.T) {
	for _, tt := range []struct {
		orbit float64 // AU
		want  string
		gain  bool
	}{
		{0.03, " K: too much starlight", false},
		{0.6, " K: too much starlight", true},
		{0.9, " K", true}, // any temperature is possible
	} {
		w := solarWorld()
		b := &w.Bodies[2]
		b.Mass, b.Radius, b.Pressure, b.Oxygen, b.Water, b.Greenhouse = EarthMass, EarthRadius, StandardAtmosphere, 0, 0, 2
		b.Orbit.A = tt.orbit * AU
		w.updateClimate(b)
		w.rateBody(b)
		ps := w.HabitabilityProblems(b)
		i := slices.IndexFunc(ps, func(p HabitabilityProblem) bool { return strings.HasPrefix(p.Text, "hot") })
		if i < 0 {
			t.Fatalf("%g AU: not hot at %.0f K", tt.orbit, b.Temperature)
		}
		if p := ps[i]; !strings.HasSuffix(p.Text, tt.want) || strings.Contains(p.Text, "at best") != (tt.want != " K") || (p.Gain > 0) != tt.gain {
			t.Errorf("%g AU: %q, gain %d", tt.orbit, p.Text, p.Gain)
		}
		if got := w.Improvable(2); got != tt.gain {
			t.Errorf("%g AU: improvable %v", tt.orbit, got)
		}
	}
}
