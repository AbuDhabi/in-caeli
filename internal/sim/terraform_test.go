package sim

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// terraWorld has a colony on a Mars-like body (0.107 Earth masses, 0.532
// Earth radii, 210 K, 0.006 atm of CO₂, ice) with terraforming known and
// plenty of goods.
func terraWorld(t *testing.T) (*World, *Colony, *Body) {
	w := marsColony(t, Manual)
	w.Research.Known[TechAtmosphericProcessors] = true
	b := &w.Bodies[2]
	b.Mass, b.Radius = 0.107*EarthMass, 0.532*EarthRadius
	b.Temperature, b.Pressure, b.Atmosphere, b.Composition = 210, 0.006*StandardAtmosphere, AtmTrace, "CO₂"
	b.Hydrosphere, b.OceanCover = HydroIce, 0
	c := &w.Colonies[1]
	for r := range NumResources {
		c.Stock[r] = 1e9
	}
	return w, c, b
}

// marsArea is Earth's surface area over the Mars-like body's: its rates
// are this much faster.
var marsArea = 1 / (0.532 * 0.532)

// work runs terraformer option o at c for days at scale 1, without the
// daily step.
func work(w *World, c *Colony, o TerraformOption, days int) {
	c.Terraform = o
	for range days {
		w.terraformWork(c, 1, Stockpile{})
	}
}

func TestCanTerraform(t *testing.T) {
	tests := []struct {
		name string
		edit func(w *World, b *Body)
		o    TerraformOption
		ok   bool
	}{
		{"mirrors", func(w *World, b *Body) {}, TerraformMirrors, true},
		{"no technology", func(w *World, b *Body) { w.Research.Known[TechAtmosphericProcessors] = false }, TerraformMirrors, false},
		{"icy world", func(w *World, b *Body) { b.Kind = KindIcyWorld }, TerraformMirrors, false},
		{"greenhouse in trace air", func(w *World, b *Body) {}, TerraformGreenhouse, false},
		{"greenhouse in thin air", func(w *World, b *Body) { b.Atmosphere = AtmThin }, TerraformGreenhouse, true},
		{"thicken", func(w *World, b *Body) {}, TerraformThicken, true},
		{"thicken a light moon", func(w *World, b *Body) { b.Mass = 0.01 * EarthMass }, TerraformThicken, false},
		{"thin trace air", func(w *World, b *Body) {}, TerraformThin, false},
		{"thin thick air", func(w *World, b *Body) { b.Pressure = 90 * StandardAtmosphere }, TerraformThin, true},
		{"oxygenate without oceans", func(w *World, b *Body) {}, TerraformOxygenate, false},
		{"oxygenate", func(w *World, b *Body) { b.Atmosphere, b.Hydrosphere = AtmEarthlike, HydroOceans }, TerraformOxygenate, true},
		{"water", func(w *World, b *Body) {}, TerraformWater, true},
		{"water at the limit", func(w *World, b *Body) { b.OceanCover = maxOceanCover }, TerraformWater, false},
	}
	for _, tt := range tests {
		w, c, b := terraWorld(t)
		tt.edit(w, b)
		err := applyNow(w, SetTerraform{Colony: c.ID, Option: tt.o})
		if (err == nil) != tt.ok {
			t.Errorf("%s: %v", tt.name, err)
		}
	}
}

func TestTerraformRates(t *testing.T) {
	near := func(got, want float64) bool { return math.Abs(got-want) <= 1e-6*math.Abs(want) }
	w, c, b := terraWorld(t)
	work(w, c, TerraformMirrors, 365)
	if got, want := b.Terraform.Warming, marsArea*365/daysPerYear; !near(got, want) {
		t.Errorf("mirrors: %g K after a year, want %g", got, want)
	}
	if got := 1e9 - c.Stock[Alloys]; !near(got, 5*365) {
		t.Errorf("mirrors used %g t alloys, want %d", got, 5*365)
	}
	work(w, c, TerraformShades, 365*100)
	if b.Terraform.Warming != -maxWarming {
		t.Errorf("shades stop at %g K, want -%d", b.Terraform.Warming, maxWarming)
	}

	w, c, b = terraWorld(t)
	work(w, c, TerraformThicken, 365)
	if got, want := b.atm(), 0.006+0.01*marsArea*365/daysPerYear; !near(got, want) {
		t.Errorf("thicken: %g atm after a year, want %g", got, want)
	}
	work(w, c, TerraformThicken, 365*1000)
	if b.atm() != maxThickAtm {
		t.Errorf("thicken stops at %g atm", b.atm())
	}
	work(w, c, TerraformThin, 365*1000)
	if b.atm() != minThinAtm {
		t.Errorf("thin stops at %g atm", b.atm())
	}

	w, c, b = terraWorld(t)
	work(w, c, TerraformWater, 365*1000)
	if b.OceanCover != maxOceanCover {
		t.Errorf("water stops at %g", b.OceanCover)
	}
	b.Composition, b.Atmosphere, b.Hydrosphere = "N₂-CO₂", AtmEarthlike, HydroOceans
	work(w, c, TerraformOxygenate, 365*1000)
	if b.Composition != "N₂-O₂" || b.Terraform.Oxygen != 1 {
		t.Errorf("oxygenated air %q, %g done", b.Composition, b.Terraform.Oxygen)
	}

	// Without its goods a terraformer does nothing and the colony is short.
	w, c, b = terraWorld(t)
	c.Stock[Volatiles] = 0
	work(w, c, TerraformThicken, 10)
	if b.atm() != 0.006 || !c.Short[Volatiles] {
		t.Errorf("thickened without volatiles: %g atm, short %v", b.atm(), c.Short[Volatiles])
	}
}

func TestTerraformStep(t *testing.T) {
	w, c, b := terraWorld(t)
	hab := b.Habitability
	// Thicken to an Earth-like atmosphere: the greenhouse warms the world
	// and the ice melts.
	b.Pressure = 0.4 * StandardAtmosphere
	work(w, c, TerraformThicken, 1)
	work(w, c, TerraformMirrors, 365*20) // warm it into the liquid range
	w.terraformStep()
	if b.Atmosphere != AtmThin && b.Atmosphere != AtmEarthlike {
		t.Fatalf("pressure class %v", b.Atmosphere)
	}
	if b.Temperature != b.Terraform.Equilibrium+Greenhouse[b.Atmosphere]+b.Terraform.Warming {
		t.Errorf("temperature %g", b.Temperature)
	}
	if b.Temperature < 273 || b.Hydrosphere != HydroOceans || b.OceanCover < meltedCover || b.Habitability <= hab {
		t.Errorf("after warming: %g K, %v, cover %g, habitability %d (was %d)", b.Temperature, b.Hydrosphere, b.OceanCover, b.Habitability, hab)
	}

	// Quick warming fades without upkeep: 10% a year.
	before := b.Terraform.Warming
	for range 365 {
		w.terraformStep()
	}
	if got, want := b.Terraform.Warming, before*math.Pow(1-warmingFade/daysPerYear, 365); math.Abs(got-want) > 1e-9*want {
		t.Errorf("faded to %g K, want %g", got, want)
	}
}

func TestTerraformKillsLife(t *testing.T) {
	w, c, b := terraWorld(t)
	b.Biosphere = Microbial
	work(w, c, TerraformMirrors, 365) // 3.5 K: not enough yet
	w.terraformStep()
	if b.Biosphere != Microbial {
		t.Fatal("life died from a small change")
	}
	work(w, c, TerraformMirrors, 365*3)
	w.terraformStep()
	if b.Biosphere != 0 || w.Surveys[2].Policy != BioSterilize {
		t.Errorf("life survives %g K of warming", b.Temperature-b.Terraform.Temperature0)
	}
}

func TestTerraformerProduces(t *testing.T) {
	w, c, b := terraWorld(t)
	c.Pops[0].Size = 1e7
	c.addFacilities(Terraformer, 0, 1)
	c.addFacilities(PowerPlant, 0, 1)
	c.Terraform = TerraformMirrors
	w.produce(c)
	if b.Terraform == nil || b.Terraform.Warming <= 0 {
		t.Error("staffed terraformer did nothing")
	}
}

func TestNextTerraform(t *testing.T) {
	w, c, _ := terraWorld(t)
	var seen []TerraformOption
	for o := w.NextTerraform(c); o != TerraformNone; o = w.NextTerraform(c) {
		seen = append(seen, o)
		c.Terraform = o
	}
	// Trace air and ice: greenhouse gases, thinning and oxygenation do not apply.
	want := []TerraformOption{TerraformMirrors, TerraformShades, TerraformThicken, TerraformWater}
	if len(seen) != len(want) {
		t.Fatalf("cycle %v, want %v", seen, want)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("cycle %v, want %v", seen, want)
		}
	}
}

func TestHabitabilityProblems(t *testing.T) {
	mars := Body{Kind: KindRocky, Mass: 0.107 * EarthMass, Radius: 0.532 * EarthRadius, Temperature: 210,
		Pressure: 0.006 * StandardAtmosphere, Atmosphere: AtmTrace, Composition: "CO₂", Hydrosphere: HydroIce}
	got := map[string]HabitabilityProblem{}
	penalties := 0
	for _, p := range HabitabilityProblems(&mars) {
		got[p.Text[:4]] = p
		penalties += p.Penalty
	}
	g := mars.Gravity()
	want := Habitability(mars.Kind, g, mars.Temperature, mars.atm(), mars.Hydrosphere, 0, mars.Composition)
	if 100-penalties > 29 || want != 0 && want != min(100-penalties, 29) {
		t.Errorf("penalties %d do not explain habitability %d", penalties, want)
	}
	if p := got["cold"]; !slices.Equal(p.Fixes, []TerraformOption{TerraformMirrors}) {
		t.Errorf("cold: %+v (greenhouse gases need a thin atmosphere)", p)
	}
	if p := got["thin"]; !slices.Equal(p.Fixes, []TerraformOption{TerraformThicken}) {
		t.Errorf("thin air: %+v", p)
	}
	if p := got["pres"]; p.Cap != 29 || got["no b"].Cap != 69 || got["grav"].Fixes != nil {
		t.Errorf("caps or gravity: %+v %+v %+v", p, got["no b"], got["grav"])
	}

	earth := Body{Kind: KindRocky, Mass: EarthMass, Radius: EarthRadius, Temperature: 288, Pressure: StandardAtmosphere,
		Atmosphere: AtmEarthlike, Composition: oxygenComp, Hydrosphere: HydroOceans, OceanCover: 0.7}
	if ps := HabitabilityProblems(&earth); len(ps) != 0 {
		t.Errorf("Earth: %+v", ps)
	}
	if ps := HabitabilityProblems(&Body{Kind: KindGasGiant}); len(ps) != 1 || ps[0].Fixes != nil {
		t.Errorf("gas giant: %+v", ps)
	}
}

func TestTerraformDescribe(t *testing.T) {
	for o := range NumTerraformOptions {
		d := o.Describe()
		if d == "" || o.Quick() != strings.Contains(d, "fades") {
			t.Errorf("%v: %q", o, d)
		}
	}
}
