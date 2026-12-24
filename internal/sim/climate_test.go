package sim

import (
	"math"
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
		if c := b.Conditions(1, 1, true); c.Habitability() != 0 || len(c.Gates) != 1 {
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

// The size of a world alone sets how many people it holds.
func TestPopulationLimit(t *testing.T) {
	w, c := bareColony(1e6)
	for _, tt := range []struct{ r, want float64 }{{1, 2e10}, {0.532, 5.66e9}, {0.273, 1.49e9}} {
		w.Bodies[0].Radius, w.Bodies[0].Habitability = tt.r*EarthRadius, 0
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
