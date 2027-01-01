package sim

import (
	"math"
	"testing"
)

// terraWorld has a colony on a Mars-like body (0.107 Earth masses, 0.532
// Earth radii, about 200 K, 0.006 atm of CO₂, ice) with an
// atmospheric processor.
func terraWorld(t *testing.T) (*World, *Colony, *Body) {
	w := marsColony(t)
	w.Research.Known[TechAtmosphericProcessors] = true
	b := &w.Bodies[2]
	b.Mass, b.Radius = 0.107*EarthMass, 0.532*EarthRadius
	b.Temperature, b.Pressure, b.Atmosphere, b.Composition = 210, 0.006*StandardAtmosphere, AtmTrace, "CO₂"
	b.Hydrosphere, b.Water = HydroIce, 0.3
	w.updateClimate(b)
	c := &w.Colonies[1]
	c.Facilities[Processor] = true
	return w, c, b
}

// spare gives colony c a surplus of life support of share of its workers.
func spare(w *World, c *Colony, share float64) {
	c.Share = [NumJobs]float64{}
	c.Share[JobLifeSupport] = w.JobNeed(c, JobLifeSupport) + w.fieldNeed(c) + share
}

// terraform runs c's processor for years with a tenth of the workers to
// spare.
func terraform(w *World, c *Colony, years float64) {
	for range int(years * daysPerYear) {
		spare(w, c, 0.1)
		w.terraformWork(c)
		w.terraformStep()
	}
}

// TestMars takes Mars through the steps of the examples in
// docs/design/terraforming.md, in the time its table of years gives.
func TestMars(t *testing.T) {
	w, c, b := terraWorld(t)
	b.Water = 0
	w.Bodies[0].Star.Age = 4.6e9 * JulianYear
	w.updateClimate(b)
	for _, tt := range []struct{ people, years float64 }{{1e6, 570}, {1e7, 180}, {1e8, 57}, {1e9, 18}} {
		c.Pops = []Pop{{Species: "human", Size: int64(tt.people)}}
		spare(w, c, 0.1)
		if got := w.TerraformYears(c); math.Abs(got-tt.years) > 0.05*tt.years {
			t.Errorf("%g people: %.0f years, want %g", tt.people, got, tt.years)
		}
	}
	w.rateBody(b)
	if b.Habitability != 0 {
		t.Errorf("habitability %d today", b.Habitability)
	}
	want := w.HabitabilityAtTargets(c)
	terraform(w, c, 19)
	if b.atm() != 1 || b.Oxygen != 1 || !near(b.Temperature, idealTemp) || b.Habitability != want || w.Terraforming(c) {
		t.Errorf("after 19 years: %g atm, oxygen %g, %g K, habitability %d, want %d", b.atm(), b.Oxygen, b.Temperature, b.Habitability, want)
	}
	if b.Composition != breathableComp || w.TerraformYears(c) != 0 {
		t.Errorf("air %q, %g years left", b.Composition, w.TerraformYears(c))
	}
	// Six comets of 7% each. Ice melts at once in this air.
	if n := CometsNeeded(b); n != 6 {
		t.Errorf("needs %d comets, want 6", n)
	}
	for range 6 {
		w.deliverAsteroid(&Ship{Body: b.ID, Asteroid: KindCometBelt})
	}
	w.terraformStep()
	if b.Hydrosphere != HydroOceans || b.Habitability < 88 || b.Habitability > 91 || CometsNeeded(b) != 0 {
		t.Errorf("with water: %v on %g, habitability %d, want about 89", b.Hydrosphere, b.Water, b.Habitability)
	}
	c.Facilities[FieldGenerator] = true
	spare(w, c, 0)
	if w.terraformStep(); b.Habitability != 100 {
		t.Errorf("with a magnetic field: habitability %d", b.Habitability)
	}
}

// The effort is split evenly over what is not at its target; what one does not
// need goes to the others.
func TestEffortSplit(t *testing.T) {
	w, c, b := terraWorld(t)
	c.Pops = []Pop{{Species: "human", Size: 1e7}}
	for _, cmd := range []Command{
		SetAirTarget{Colony: c.ID, Target: AirPressure, Value: 2}, SetAirTarget{Colony: c.ID, Target: AirOxygen, Value: 0.5},
		SetAirTarget{Colony: c.ID, Target: AirGreenhouse, Value: 0.5}} {
		if err := applyNow(w, cmd); err != nil {
			t.Fatal(err)
		}
	}
	spare(w, c, 0.1)
	want := math.Sqrt(0.1*w.Workers(c)/1000) / b.area()
	if got := w.TerraformEffort(c); !near(got, want) {
		t.Fatalf("effort %g, want %g", got, want)
	}
	day := want / daysPerYear
	if w.CanChangeAir(c, AirOxygen) == nil || !near(w.AirRate(c, AirPressure), want/2*0.0002) || !near(w.AirRate(c, AirGreenhouse), -want/2*0.0005) ||
		w.AirRate(c, AirOxygen) != 0 {
		t.Errorf("in thin air: rates %g, %g, %g", w.AirRate(c, AirPressure), w.AirRate(c, AirOxygen), w.AirRate(c, AirGreenhouse))
	}
	atm := b.atm()
	if w.terraformWork(c); !near(b.atm(), atm+day/2*0.0002) || !near(b.Greenhouse, -day/2*0.0005) || b.Oxygen != 0 {
		t.Errorf("two targets: %g atm, oxygen %g, greenhouse %g", b.atm(), b.Oxygen, b.Greenhouse)
	}
	// Oxygen is a tenth of its share of a day away.
	b.Pressure, b.Oxygen = StandardAtmosphere, 0.5-day/30*0.0002
	g := b.Greenhouse
	left := (day - day/30) / 2
	if w.terraformWork(c); b.Oxygen != 0.5 || !near(b.atm(), 1+left*0.0002) || !near(b.Greenhouse, g-left*0.0005) {
		t.Errorf("three targets: %g atm, oxygen %g, greenhouse %g", b.atm(), b.Oxygen, b.Greenhouse)
	}
	// Down as well as up, and exactly to the target.
	b.Pressure = 2*StandardAtmosphere + 1
	if w.terraformWork(c); b.atm() != 2 {
		t.Errorf("thinned to %g atm", b.atm())
	}
	// Without a surplus nothing happens, and it takes forever.
	spare(w, c, 0)
	g = b.Greenhouse
	if w.terraformWork(c); b.Greenhouse != g || !math.IsInf(w.TerraformYears(c), 1) {
		t.Errorf("without a surplus: greenhouse %g, %g years", b.Greenhouse, w.TerraformYears(c))
	}
	// Back to automation.
	if err := applyNow(w, SetAirTarget{Colony: c.ID, Target: AirPressure, Auto: true}); err != nil || w.AirGoal(c, AirPressure) != 1 {
		t.Errorf("automatic: %v, target %g", err, w.AirGoal(c, AirPressure))
	}
	for _, cmd := range []SetAirTarget{{Colony: 9}, {Target: NumAirTargets}, {Value: 5.1}, {Value: -1}, {Value: math.NaN()},
		{Target: AirOxygen, Value: 1.1}, {Target: AirGreenhouse, Value: 0.4}, {Target: AirGreenhouse, Value: 3.1}} {
		if cmd.Colony == 0 {
			cmd.Colony = c.ID
		}
		if applyNow(w, cmd) == nil {
			t.Errorf("%+v accepted", cmd)
		}
	}
}

func TestCanChangeAir(t *testing.T) {
	for _, tt := range []struct {
		name string
		edit func(b *Body)
		t    AirTarget
		ok   bool
	}{
		{"add air", func(b *Body) {}, AirPressure, true},
		{"add air to a Ceres", func(b *Body) { b.Mass, b.Radius = 1.6e-4*EarthMass, 0.074*EarthRadius }, AirPressure, false},
		{"thin the air of a Ceres", func(b *Body) {
			b.Mass, b.Radius, b.Pressure = 1.6e-4*EarthMass, 0.074*EarthRadius, 2*StandardAtmosphere
		}, AirPressure, true},
		{"icy world", func(b *Body) { b.Kind = KindIcyWorld }, AirPressure, true},
		{"oxygen in trace air", func(b *Body) {}, AirOxygen, false},
		{"oxygen", func(b *Body) { b.Pressure = 0.1 * StandardAtmosphere }, AirOxygen, true},
		{"greenhouse", func(b *Body) {}, AirGreenhouse, true},
		{"greenhouse without air", func(b *Body) { b.Pressure = 0 }, AirGreenhouse, false},
	} {
		w, c, b := terraWorld(t)
		tt.edit(b)
		if err := w.CanChangeAir(c, tt.t); (err == nil) != tt.ok {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
}

// A world under ice first gets a greenhouse strong enough to melt it, then
// the weaker one that keeps it at its best.
func TestThaw(t *testing.T) {
	w, c, b := terraWorld(t)
	b.Pressure, b.Water = 2*StandardAtmosphere, 1
	if err := applyNow(w, SetAirTarget{Colony: c.ID, Target: AirPressure, Value: 2}); err != nil {
		t.Fatal(err)
	}
	w.updateClimate(b)
	frozen := w.AirGoal(c, AirGreenhouse)
	b.Greenhouse = frozen - 1
	if w.updateClimate(b); b.Hydrosphere != HydroOceans {
		t.Fatalf("still %v at %g K", b.Hydrosphere, b.Temperature)
	}
	if thawed := w.AirGoal(c, AirGreenhouse); thawed >= frozen {
		t.Errorf("greenhouse target %g after the thaw, %g before", thawed, frozen)
	} else {
		b.Greenhouse = thawed - 1
	}
	if w.updateClimate(b); b.Hydrosphere != HydroOceans || !near(b.Temperature, idealTemp) {
		t.Errorf("%v at %g K", b.Hydrosphere, b.Temperature)
	}
	// An ocean under ice stays one while the surface is frozen.
	b.Greenhouse, b.Hydrosphere = 0, HydroSubsurface
	if w.updateClimate(b); b.Hydrosphere != HydroSubsurface {
		t.Errorf("subsurface ocean became %v", b.Hydrosphere)
	}
}

// Added air leaks from a small world, and the processor puts it back.
func TestLeak(t *testing.T) {
	w, c, b := terraWorld(t)
	b.Mass, b.Radius, b.Pressure = 8.6e-4*EarthMass, 0.08*EarthRadius, StandardAtmosphere
	w.updateClimate(b)
	b.startTerraform()
	if !b.HoldsAir() || b.airLeak() < 1e-4 {
		t.Fatalf("ratio %g, leak %g a year", b.RetentionRatio(), b.airLeak())
	}
	leak := b.airLeak()
	w.terraformStep()
	if want := 1 - leak/daysPerYear; !near(b.atm(), want) {
		t.Errorf("%g atm after a day, want %g", b.atm(), want)
	}
	b.Oxygen, b.Greenhouse = 1, w.AirGoal(c, AirGreenhouse)-1
	if w.Terraforming(c) {
		t.Error("a trifle of leaked air counts as work for the workers")
	}
	c.Pops = []Pop{{Species: "human", Size: 1e7}}
	spare(w, c, 0.1)
	if w.terraformWork(c); b.atm() != 1 {
		t.Errorf("not topped up: %g atm", b.atm())
	}
}

func TestTerraformKillsLife(t *testing.T) {
	for _, tt := range []struct {
		name string
		edit func(b *Body)
		dies bool
	}{
		{"nothing", func(b *Body) {}, false},
		{"9 K", func(b *Body) { b.Greenhouse += 9.0 / 33 }, false},
		{"10 K", func(b *Body) { b.Greenhouse += 10.1 / 33 }, true},
		{"thinner air of the same class", func(b *Body) { b.Pressure *= 0.9 }, false},
		{"thin air", func(b *Body) { b.Pressure *= 0.49 }, true},
		{"less oxygen", func(b *Body) { b.Oxygen = 0.7 }, true},
		{"a little less oxygen", func(b *Body) { b.Oxygen = 0.9 }, false},
		{"ice", func(b *Body) { b.Greenhouse -= 1.1 }, true},
		{"water", func(b *Body) { b.Water += 0.1 }, false},
	} {
		w, _, b := terraWorld(t)
		b.Pressure, b.Oxygen, b.Greenhouse, b.Hydrosphere = StandardAtmosphere, 1, 1.4, HydroOceans
		w.updateClimate(b)
		b.Biosphere = Microbial
		b.startTerraform()
		tt.edit(b)
		w.terraformStep()
		if dead := b.Biosphere == 0; dead != tt.dies || dead && w.Surveys[2].Policy != BioSterilize {
			t.Errorf("%s: biosphere %d at %g K, %v", tt.name, b.Biosphere, b.Temperature, b.Hydrosphere)
		}
	}
	// Water on a dry world.
	w, _, b := terraWorld(t)
	b.Pressure, b.Greenhouse, b.Water = StandardAtmosphere, 1.4, 0
	w.updateClimate(b)
	b.Biosphere = Microbial
	w.deliverAsteroid(&Ship{Body: b.ID, Asteroid: KindCometBelt})
	if w.terraformStep(); b.Hydrosphere != HydroOceans || b.Biosphere != Microbial {
		t.Errorf("a comet: %v, biosphere %d", b.Hydrosphere, b.Biosphere)
	}
}

func TestMagneticField(t *testing.T) {
	w, c, b := terraWorld(t)
	b.Pressure, b.Oxygen, b.Greenhouse = 0.7*StandardAtmosphere, 1, 2
	b.Hydrosphere, b.Water = HydroOceans, 0.6
	w.updateClimate(b)
	w.rateBody(b)
	bare, need := b.Habitability, w.JobNeed(c, JobLifeSupport)
	c.Facilities[FieldGenerator] = true
	target := w.AutoTarget(c)[JobLifeSupport]
	spare(w, c, 0)
	if !near(c.Share[JobLifeSupport], need+0.05/w.Modifier(ModLifeSupport)/w.InfrastructureGain(c)) || target < c.Share[JobLifeSupport] {
		t.Errorf("life support %g for a need of %g, automatic target %g", c.Share[JobLifeSupport], need, target)
	}
	w.terraformStep()
	if !b.Shielded() || b.Habitability <= bare {
		t.Errorf("shielded habitability %d, bare %d", b.Habitability, bare)
	}
	// Enough for the people, not for the field: no field, and nobody dies.
	for range 2 { // the need rises when the field fails
		c.Share[JobLifeSupport] = w.JobNeed(c, JobLifeSupport) + 0.01
		w.terraformStep()
	}
	if w.checkLifeSupport(c); b.Shielded() || b.Habitability != bare || c.Failing {
		t.Errorf("without a surplus: shielded %v, habitability %d (was %d), failing %v", b.Shielded(), b.Habitability, bare, c.Failing)
	}
	spare(w, c, 0.1)
	if w.terraformStep(); !b.Shielded() {
		t.Error("the field did not come back")
	}
	if err := applyNow(w, SetField{Colony: c.ID}); err != nil || w.fieldNeed(c) != 0 {
		t.Errorf("switched off: %v, need %g", err, w.fieldNeed(c))
	}
	if w.terraformStep(); b.Shielded() {
		t.Error("the field holds while switched off")
	}
	c.Facilities[FieldGenerator] = false
	if applyNow(w, SetField{Colony: c.ID, On: true}) == nil {
		t.Error("switched on without a generator")
	}
}

// Automatic targets give a fifth of what the needs leave to terraforming, as
// long as there is work.
func TestTerraformAllocation(t *testing.T) {
	w, c, b := terraWorld(t)
	c.Stability = 100 // no patronage expected
	rest := func() float64 { x := w.AutoTarget(c); return x[JobIndustry] + x[JobResearch] }
	busy := rest()
	b.Pressure, b.Oxygen = StandardAtmosphere, 1
	b.Greenhouse = w.AirGoal(c, AirGreenhouse) - 1
	if done := rest(); w.Terraforming(c) || !near(busy, 0.8*done) {
		t.Errorf("%g left for industry and research with work, %g without", busy, done)
	}
}

func TestProcessorAutomation(t *testing.T) {
	w, c, b := terraWorld(t)
	only(c, Relay)
	c.Pops = []Pop{{Species: "human", Size: 1e9}}
	w.startJobs(c)
	for _, tt := range []struct {
		name string
		edit func()
		want bool
	}{
		{"Mars", func() {}, true},
		{"native life", func() { b.Biosphere = Microbial }, false},
		{"too little gravity", func() { b.Biosphere = 0; b.Mass /= 20 }, false},
	} {
		tt.edit()
		if got, ok := w.chooseBuild(c); !ok || (got == Processor) != tt.want {
			t.Errorf("%s: builds %v, %v", tt.name, got, ok)
		}
	}
}

func TestRetention(t *testing.T) {
	for _, tt := range []struct {
		name       string
		mass, r, k float64 // Earth masses, Earth radii, K
		holds      bool
	}{
		{"Mars", 0.107, 0.532, 210, true},
		{"Moon", 0.0123, 0.273, 250, true},
		{"Titan", 0.0225, 0.404, 94, true},
		{"Ceres", 1.6e-4, 0.074, 168, false},
	} {
		b := Body{Mass: tt.mass * EarthMass, Radius: tt.r * EarthRadius, Temperature: tt.k}
		if b.HoldsAir() != tt.holds {
			t.Errorf("%s: ratio %.2f, holds air %v", tt.name, b.RetentionRatio(), b.HoldsAir())
		}
		if tt.holds && b.airLeak() > 1e-6 {
			t.Errorf("%s leaks %g of its air a year", tt.name, b.airLeak())
		}
	}
	// A marginal world leaks noticeably.
	b := Body{Mass: 4.5e-4 * EarthMass, Radius: 0.08 * EarthRadius, Temperature: 120}
	if r := b.RetentionRatio(); r < holdRatio || r > 3.5 || b.airLeak() < 1e-4 {
		t.Errorf("marginal: ratio %.2f, leak %g/year", r, b.airLeak())
	}
}

func TestNaturalField(t *testing.T) {
	for _, tt := range []struct {
		k            BodyKind
		mass         float64 // Earth masses
		moon, locked bool
		want         bool
	}{
		{KindRocky, 1, false, false, true},
		{KindRocky, 0.107, false, false, false},
		{KindRocky, 1, true, false, false},
		{KindSuperEarth, 3, false, true, false},
		{KindGasGiant, 300, false, false, true},
		{KindIcyWorld, 0.02, true, false, false},
	} {
		if got := NaturalField(tt.k, tt.mass*EarthMass, tt.moon, tt.locked); got != tt.want {
			t.Errorf("%v %g Earth masses moon %v locked %v: %v", tt.k, tt.mass, tt.moon, tt.locked, got)
		}
	}
}

func TestShowTerraform(t *testing.T) {
	w, c, _ := terraWorld(t)
	if err := applyNow(w, ShowTerraform{Colony: c.ID}); err != nil || !c.HideTerraform {
		t.Fatalf("hide: %v, hidden %v", err, c.HideTerraform)
	}
	if err := applyNow(w, ShowTerraform{Colony: c.ID, Show: true}); err != nil || c.HideTerraform {
		t.Errorf("show: %v, hidden %v", err, c.HideTerraform)
	}
}

// A world counts as improvable if some target can bring it above 0.
func TestImprovable(t *testing.T) {
	w := solarWorld()
	base := w.Bodies[2]
	for _, tt := range []struct {
		name  string
		setup func(b *Body)
		want  bool
	}{
		{"Mars", func(b *Body) {}, true},
		{"a giant", func(b *Body) { b.Kind = KindGasGiant }, false},
		{"too light", func(b *Body) { b.Mass /= 100 }, false},
		{"far out, but thick air warms it", func(b *Body) { b.Orbit.A = 9 * AU }, true},
		{"too hot to hold air", func(b *Body) { b.Orbit.A, b.Mass, b.Radius = 0.3*AU, 0.01*EarthMass, 0.3*EarthRadius }, false},
		{"scorched", func(b *Body) { b.Orbit.A = 0.1 * AU }, false},
	} {
		w.Bodies[2] = base
		b := &w.Bodies[2]
		b.Mass, b.Radius, b.Pressure = 0.8*EarthMass, 0.9*EarthRadius, 0.006*StandardAtmosphere
		tt.setup(b)
		w.updateClimate(b)
		w.rateBody(b)
		before := *b
		if got := w.Improvable(2); got != tt.want || b.Habitability != 0 {
			t.Errorf("%s: improvable %v at habitability %d, %.0f K", tt.name, got, b.Habitability, b.Temperature)
		}
		if *b != before {
			t.Errorf("%s: asking changed the world", tt.name)
		}
	}
}

// Whether a world can be improved depends on who is to live there.
func TestImprovableForSpecies(t *testing.T) {
	w := solarWorld()
	b := &w.Bodies[2]
	b.Mass, b.Radius, b.Pressure, b.Orbit.A = 0.8*EarthMass, 0.9*EarthRadius, 0.006*StandardAtmosphere, 0.45*AU
	w.updateClimate(b)
	hot := Needs{Gravity: 1, Temperature: 420, Pressure: 1}
	if w.improvable(2, Humans) || !w.improvable(2, hot) {
		t.Errorf("humans %v, those who like it hot %v", w.improvable(2, Humans), w.improvable(2, hot))
	}
	if heavy := (Needs{Gravity: 50, Temperature: 420, Pressure: 1}); w.improvable(2, heavy) {
		t.Error("improvable at a tenth of the gravity they need")
	}
}
