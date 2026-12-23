package sim

import (
	"math"
	"testing"
)

// powerWorld is a Sun with an airless world, a Mars-like world and a
// planet with a moon, at the given distances, plus solarWorld's Earth.
func powerWorld() *World {
	w := solarWorld() // 0 Sun, 1 Earth (1 atm, oceans), 2 Mars
	sun := SolarGM
	w.Bodies[2].Pressure = 0.006 * StandardAtmosphere
	w.Bodies = append(w.Bodies,
		Body{ID: 3, Name: "Rock", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: AU, GM: sun}},
		Body{ID: 4, Name: "Giant", Kind: KindGasGiant, Parent: 0, Orbit: Orbit{A: 5 * AU, GM: sun}},
		Body{ID: 5, Name: "Moon", Kind: KindRocky, Parent: 4, Orbit: Orbit{A: 1e9, GM: 1e17}},
		Body{ID: 6, Name: "Dry", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: AU, GM: sun}, Pressure: 0.3 * StandardAtmosphere},
	)
	return w
}

func TestPlantOutput(t *testing.T) {
	w := powerWorld()
	tests := []struct {
		body                      BodyID
		solar, renewable, nuclear float64 // MW
	}{
		{1, 1000, 1000, 1000},                                      // Earth: where solar and renewable are rated
		{3, 1000 * math.Exp(0.5), 0, 1000},                         // airless at 1 AU: more sun, no wind
		{2, 1000 * math.Exp(0.5*0.994) / (1.524 * 1.524), 0, 1000}, // Mars: trace air is not enough for wind
		{5, 1000 * math.Exp(0.5) / 25, 0, 1000},                    // a moon takes its planet's distance
		{6, 1000 * math.Exp(0.35), 150, 1000},                      // thin dry air: half the wind share at 0.3 atm
	}
	for _, tt := range tests {
		for _, c := range []struct {
			t    FacilityType
			want float64
		}{{SolarPlant, tt.solar}, {RenewablePlant, tt.renewable}, {NuclearPlant, tt.nuclear}} {
			if got := w.PlantOutput(c.t, tt.body); math.Abs(got-c.want) > 1e-9*max(1, c.want) {
				t.Errorf("%s %v: %g MW, want %g", w.Bodies[tt.body].Name, c.t, got, c.want)
			}
		}
	}
}

func TestBestPlant(t *testing.T) {
	w := powerWorld()
	for _, tt := range []struct {
		body BodyID
		want FacilityType
	}{{1, RenewablePlant}, {3, SolarPlant}, {2, SolarPlant}, {5, NuclearPlant}} {
		c := &Colony{Body: tt.body}
		if got := w.bestPlant(c); got != tt.want {
			t.Errorf("%s: %v, want %v", w.Bodies[tt.body].Name, got, tt.want)
		}
	}
}

// TestBestPlantTechnology checks that automation counts technology: solar
// power on Mars makes 71% of its rating, too little beside fusion; with
// antimatter catalysis nuclear plants make twice what others do on Earth.
func TestBestPlantTechnology(t *testing.T) {
	w := powerWorld()
	w.learn(TechFusionReactor)
	w.learn(TechAneutronicFusion)
	for _, tt := range []struct {
		body BodyID
		last TechID
		want FacilityType
	}{{1, TechFusionReactor, RenewablePlant}, {2, TechFusionReactor, NuclearPlant}, {1, TechAntimatterCatalysis, NuclearPlant}} {
		w.learn(tt.last)
		if got := w.bestPlant(&Colony{Body: tt.body}); got != tt.want {
			t.Errorf("%s: %v, want %v", w.Bodies[tt.body].Name, got, tt.want)
		}
	}
}

// TestFissionFuel checks that nuclear plants burn fissiles only for the
// load other plants leave, stop without fuel, and burn none with fusion.
func TestFissionFuel(t *testing.T) {
	run := func(fuel float64, fusion bool) *Colony {
		w := powerWorld()
		w.Research.Known[TechFusionReactor] = fusion
		w.Research.Mods = [NumModifiers]float64{}
		c := Colony{Body: 1, Pops: []Pop{{Species: "human", Size: 1e8}}}
		c.addFacilities(NuclearPlant, 0, 2)
		c.addFacilities(RenewablePlant, 0, 1)
		c.addFacilities(Factory, Components, 20) // 1 600 MW
		c.Stock[Fissiles] = fuel
		c.Stock[Metals], c.Stock[Silicates], c.Stock[RareElements] = 1e9, 1e9, 1e9
		w.Colonies = []Colony{c}
		w.produce(&w.Colonies[0])
		return &w.Colonies[0]
	}
	c := run(1e3, false)
	// 1 000 MW renewable; the nuclear plants make the other 600 MW.
	if want := 0.6 * FissionFuel; math.Abs(c.Consumed[Fissiles]-want) > 1e-9 || c.PowerMet() < 1 {
		t.Errorf("burned %g t, want %g; power met %g", c.Consumed[Fissiles], want, c.PowerMet())
	}
	if c.Short[Fissiles] {
		t.Error("short of fissiles with fuel for years")
	}
	c = run(0, false)
	if c.PowerSupply > 1000+1e-9 || !c.Short[Fissiles] {
		t.Errorf("no fuel: supply %g MW, short %v", c.PowerSupply, c.Short[Fissiles])
	}
	c = run(0, true)
	if c.Consumed[Fissiles] != 0 || c.PowerMet() < 1 {
		t.Errorf("fusion: burned %g t, power met %g", c.Consumed[Fissiles], c.PowerMet())
	}
}

func TestShipPower(t *testing.T) {
	w := powerWorld()
	cl := ShipClass{Parts: []Part{{CompHull, 1}, {CompSurveySensors, 1}, {CompAutomationCore, 1}, {CompSolarArray, 1}}}
	s := Ship{Stats: cl.Stats(), Body: 3}
	if got := w.ShipPower(&s); got != 1 {
		t.Errorf("solar at 1 AU: %g", got)
	}
	s.Body = 4 // 5 AU: 4 kW of the 11 kW it uses
	if got, want := w.ShipPower(&s), 100e3/25/11e3; math.Abs(got-want) > 1e-9 {
		t.Errorf("solar at 5 AU: %g, want %g", got, want)
	}
	cl.Parts[3] = Part{CompFissionReactor, 1}
	s.Stats = cl.Stats()
	if got := w.ShipPower(&s); got != 1 {
		t.Errorf("reactor at 5 AU: %g", got)
	}
	s.Body = NoBody // between the stars
	if got := w.ShipPower(&s); got != 1 {
		t.Errorf("reactor in interstellar space: %g", got)
	}
}

func TestFitPower(t *testing.T) {
	w := powerWorld()
	cl := ShipClass{Parts: []Part{{CompHull, 1}, {CompRefinery, 1}, {CompAutomationCore, 1}}}
	w.fitPower(&cl)
	if st := cl.Stats(); st.Reactor < st.PowerUse || cl.Parts[3] != (Part{CompFissionReactor, 6}) {
		t.Errorf("fitted %v", cl.Parts)
	}
}

func TestBuildPlantRefused(t *testing.T) {
	w := powerWorld()
	w.Colonies[0].Body = 3 // airless
	if applyNow(w, AddBuildItem{Colony: 0, Type: RenewablePlant}) == nil {
		t.Error("renewable plant queued on an airless world")
	}
	if err := applyNow(w, AddBuildItem{Colony: 0, Type: SolarPlant}); err != nil {
		t.Error(err)
	}
}

func TestMigratePower(t *testing.T) {
	w := solarWorld()
	w.PowerTypes = false
	c := &w.Colonies[0]
	fuel := c.Stock[Fissiles]
	w.Classes[0].Parts = w.Classes[0].Parts[:len(w.Classes[0].Parts)-1] // as saved: no reactor
	w.Classes = append(w.Classes, ShipClass{Name: "Old laser boat", Parts: []Part{{CompHull, 1}, {CompLaser, 2}, {CompAutomationCore, 1}}})
	w.launch(c, &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[len(w.Ships)-1]
	mass := s.Stats.DryMass
	w.migratePower()
	if want := fuel + float64(c.Count(NuclearPlant, 0))*kitFuelDays*FissionFuel; math.Abs(c.Stock[Fissiles]-want) > 1e-9*want {
		t.Errorf("fissiles %g, want %g", c.Stock[Fissiles], want)
	}
	for _, cl := range w.Classes {
		if st := cl.Stats(); st.Reactor+st.Solar < st.PowerUse {
			t.Errorf("%s: %g W of %g", cl.Name, st.Reactor+st.Solar, st.PowerUse)
		}
	}
	if s.Stats.Reactor == 0 || s.Stats.DryMass != mass || !w.PowerTypes {
		t.Errorf("ship stats %+v", s.Stats)
	}
}

func TestAutomationBuildsPlant(t *testing.T) {
	for _, tt := range []struct {
		body  BodyID
		short bool // of fissiles
		want  FacilityType
	}{
		{1, false, RenewablePlant},
		{3, false, SolarPlant},
		{5, false, NuclearPlant},
		{5, true, 0}, // more reactors without fuel do not help
	} {
		w := powerWorld()
		c := &w.Colonies[0]
		c.Body, c.Queue, c.Facilities = tt.body, nil, nil
		c.addFacilities(NuclearPlant, 0, 1)
		c.Facilities[0].Staffed = 1
		c.PowerSupply, c.PowerDemand = 1, 10
		c.Short = [NumResources]bool{Fissiles: tt.short}
		c.Produced[Food] = 1e12
		it, _, ok := w.chooseBuild(c)
		if tt.short && ok && it.Type == NuclearPlant || !tt.short && (!ok || it.Type != tt.want) {
			t.Errorf("%s, short %v: %+v %v, want %v", w.Bodies[tt.body].Name, tt.short, it, ok, tt.want)
		}
	}
}
