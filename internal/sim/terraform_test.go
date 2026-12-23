package sim

import (
	"math"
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
		c.Stock[r] = 1e13
	}
	return w, c, b
}

// marsArea is Earth's surface area over the Mars-like body's: its rates
// are this much faster.
var marsArea = 1 / (0.532 * 0.532)

// work runs terraformer option o at c for days at scale 1, without the
// daily step.
func work(w *World, c *Colony, o TerraformOption, days int) {
	c.Terraform = [NumTerraformOptions]float64{}
	c.Terraform[o] = 1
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
		{"add air", func(w *World, b *Body) {}, TerraformAtmosphere, true},
		{"add air to a Ceres", func(w *World, b *Body) { b.Mass, b.Radius = 1.6e-4*EarthMass, 0.074*EarthRadius }, TerraformAtmosphere, false},
		{"air at the target", func(w *World, b *Body) { b.Pressure = StandardAtmosphere }, TerraformAtmosphere, false},
		{"vent thick air", func(w *World, b *Body) { b.Pressure = 90 * StandardAtmosphere }, TerraformAtmosphere, true},
		{"shield", func(w *World, b *Body) {}, TerraformShield, true},
		{"shield a world with a field", func(w *World, b *Body) { b.MagneticField = true }, TerraformShield, false},
		{"oxygenate without oceans", func(w *World, b *Body) {}, TerraformOxygenate, false},
		{"oxygenate", func(w *World, b *Body) { b.Atmosphere, b.Hydrosphere = AtmEarthlike, HydroOceans }, TerraformOxygenate, true},
		{"water", func(w *World, b *Body) {}, TerraformWater, true},
		{"water at the limit", func(w *World, b *Body) { b.OceanCover = maxOceanCover }, TerraformWater, false},
	}
	for _, tt := range tests {
		w, c, b := terraWorld(t)
		tt.edit(w, b)
		err := w.CanTerraform(c, tt.o)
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
	if got := 1e13 - c.Stock[Alloys]; !near(got, 5e3*365) {
		t.Errorf("mirrors used %g t alloys, want %g", got, 5e3*365)
	}
	work(w, c, TerraformShades, 365*100)
	if b.Terraform.Warming != -maxWarming {
		t.Errorf("shades stop at %g K, want -%d", b.Terraform.Warming, maxWarming)
	}

	w, c, b = terraWorld(t)
	work(w, c, TerraformAtmosphere, 365)
	if got, want := b.atm(), 0.006+0.01*marsArea*365/daysPerYear; !near(got, want) {
		t.Errorf("thicken: %g atm after a year, want %g", got, want)
	}
	work(w, c, TerraformAtmosphere, 365*1000)
	if b.atm() != DefaultAtmTarget {
		t.Errorf("thickening stops at %g atm, want the target", b.atm())
	}
	volatiles := c.Stock[Volatiles]
	c.AtmTarget = 0.5
	work(w, c, TerraformAtmosphere, 365*1000)
	if b.atm() != 0.5 || c.Stock[Volatiles] != volatiles {
		t.Errorf("thinning stops at %g atm, used %g t volatiles", b.atm(), volatiles-c.Stock[Volatiles])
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
	work(w, c, TerraformAtmosphere, 10)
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
	work(w, c, TerraformAtmosphere, 1)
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
	c.addFacilities(NuclearPlant, 0, 1)
	c.Terraform[TerraformMirrors] = 1
	w.produce(c)
	if b.Terraform == nil || b.Terraform.Warming <= 0 {
		t.Error("staffed terraformer did nothing")
	}
}

func TestTerraformWeights(t *testing.T) {
	// Mirrors at weight 3 and water at weight 1 share one terraformer.
	w, c, b := terraWorld(t)
	c.Terraform[TerraformMirrors], c.Terraform[TerraformWater] = 3, 1
	c.Terraform[TerraformOxygenate] = 5 // cannot work here: no share
	w.terraformWork(c, 1, Stockpile{})
	near := func(got, want float64) bool { return math.Abs(got-want) <= 1e-9*want }
	if got, want := b.Terraform.Warming, 0.75*marsArea/daysPerYear; !near(got, want) {
		t.Errorf("mirrors warmed %g K, want %g", got, want)
	}
	if got, want := b.OceanCover, 0.25*0.001*marsArea/daysPerYear; !near(got, want) {
		t.Errorf("water added %g, want %g", got, want)
	}
}

func TestShieldAndRadiation(t *testing.T) {
	w, c, b := terraWorld(t)
	b.Pressure, b.Atmosphere, b.Composition = 0.3*StandardAtmosphere, AtmThin, oxygenComp
	b.Hydrosphere, b.OceanCover, b.Temperature = HydroOceans, 0.6, 288
	b.startTerraform().Equilibrium = 288 - Greenhouse[AtmThin]
	w.terraformStep()
	bare := b.Habitability
	c.Terraform[TerraformShield] = 1
	w.terraformWork(c, shieldNeed(b)/2, Stockpile{}) // half the terraformers it needs
	w.terraformStep()
	if b.Shielded() || b.Habitability != bare {
		t.Fatalf("half a shield works: habitability %d (was %d)", b.Habitability, bare)
	}
	w.terraformWork(c, shieldNeed(b), Stockpile{})
	w.terraformStep()
	if !b.Shielded() || b.Habitability != bare+radiationPenalty {
		t.Errorf("shielded habitability %d, want %d", b.Habitability, bare+radiationPenalty)
	}
	w.terraformStep() // no work today: the shield is down
	if b.Shielded() {
		t.Error("the shield holds without upkeep")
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

func TestHabitabilityProblems(t *testing.T) {
	mars := Body{Kind: KindRocky, Mass: 0.107 * EarthMass, Radius: 0.532 * EarthRadius, Temperature: 210,
		Pressure: 0.006 * StandardAtmosphere, Atmosphere: AtmTrace, Composition: "CO₂", Hydrosphere: HydroIce}
	got := map[string]HabitabilityProblem{}
	for _, p := range (&World{}).HabitabilityProblems(&mars) {
		got[p.Text[:4]] = p
	}
	for _, k := range []string{"cold", "thin", "wate", "radi"} {
		if got[k].Penalty <= 0 {
			t.Errorf("%s: %+v", k, got[k])
		}
	}
	if got["pres"].Cap != 29 || got["no b"].Cap != 69 || got["grav"] != (HabitabilityProblem{}) {
		t.Errorf("caps: %+v %+v %+v", got["pres"], got["no b"], got["grav"])
	}
	ceres := mars
	ceres.Mass, ceres.Radius = 1.6e-4*EarthMass, 0.074*EarthRadius
	got = map[string]HabitabilityProblem{}
	for _, p := range (&World{}).HabitabilityProblems(&ceres) {
		got[p.Text[:4]] = p
	}
	if got["grav"].Cap != 29 {
		t.Errorf("Ceres gravity: %+v", got["grav"])
	}

	earth := Body{Kind: KindRocky, Mass: EarthMass, Radius: EarthRadius, Temperature: 288, Pressure: StandardAtmosphere,
		Atmosphere: AtmEarthlike, Composition: oxygenComp, Hydrosphere: HydroOceans, OceanCover: 0.7}
	if ps := (&World{}).HabitabilityProblems(&earth); len(ps) != 0 {
		t.Errorf("Earth: %+v", ps)
	}
	if ps := (&World{}).HabitabilityProblems(&Body{Kind: KindGasGiant}); len(ps) != 1 {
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

func TestShowTerraform(t *testing.T) {
	w, c, _ := terraWorld(t)
	if err := applyNow(w, ShowTerraform{Colony: c.ID}); err != nil || !c.HideTerraform {
		t.Fatalf("hide: %v, hidden %v", err, c.HideTerraform)
	}
	if err := applyNow(w, ShowTerraform{Colony: c.ID, Show: true}); err != nil || c.HideTerraform {
		t.Errorf("show: %v, hidden %v", err, c.HideTerraform)
	}
}

func TestTerraformStatus(t *testing.T) {
	w, c, b := terraWorld(t) // cold, trace air, ice, no field
	want := map[TerraformOption]string{
		TerraformGreenhouse: "n/a", TerraformMirrors: "needed", TerraformShades: "no need",
		TerraformAtmosphere: "too thin", TerraformOxygenate: "n/a", TerraformWater: "needed", TerraformShield: "needed",
	}
	for o, s := range want {
		if got := w.TerraformStatus(c, o); got != s {
			t.Errorf("%v: %q, want %q", o, got, s)
		}
	}
	// Warmed into the comfortable range by mirrors: kept only by upkeep.
	b.startTerraform().Warming = 80
	b.Temperature = 290
	b.Pressure = StandardAtmosphere
	b.Composition = oxygenComp
	b.OceanCover = 0.6
	for o, s := range map[TerraformOption]string{
		TerraformMirrors: "upkeep", TerraformShades: "ok", TerraformAtmosphere: "ok",
		TerraformOxygenate: "done", TerraformWater: "ok", TerraformShield: "no need",
	} {
		if got := w.TerraformStatus(c, o); got != s {
			t.Errorf("warmed %v: %q, want %q", o, got, s)
		}
	}
	b.Pressure = 1.1 * StandardAtmosphere
	if got := w.TerraformStatus(c, TerraformAtmosphere); got != "too thick" {
		t.Errorf("1.1 atm for a 1 atm target: %q", got)
	}
	// Within 1% of the target is at the target: Kahalsa sat at
	// 0.9999983 atm (the slow air leak since its terraformers stopped)
	// and was still listed as "too thin".
	for _, tt := range []struct {
		atm  float64
		want string
	}{
		{1 - 1.68e-6, "ok"},
		{0.995, "ok"},
		{1.005, "ok"},
		{0.98, "too thin"},
		{1.02, "too thick"},
	} {
		b.Pressure = tt.atm * StandardAtmosphere
		if got := w.TerraformStatus(c, TerraformAtmosphere); got != tt.want {
			t.Errorf("%g atm for a 1 atm target: %q, want %q", tt.atm, got, tt.want)
		}
	}
}
