package sim

import (
	"bytes"
	"math"
	"testing"
)

// beltWorld is solarWorld with an asteroid belt, body 3, and a manned tug there.
func beltWorld() (*World, *Ship) {
	w := solarWorld()
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Belt", Kind: KindAsteroidBelt, Parent: 0, Orbit: Orbit{A: 2.7 * AU, GM: SolarGM},
		Deposits: []Deposit{{Resource: Metals, Amount: 3e12, Access: 2}, {Resource: Silicates, Amount: 1e12, Access: 1.5}}})
	w.startSurveys()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Body, s.Stats.Tow, s.Supplies, s.Propellant = 3, true, 1e6, s.Stats.Propellant
	return w, s
}

func TestAsteroidCapture(t *testing.T) {
	w, s := beltWorld()
	if (CaptureAsteroid{Ship: s.ID}).apply(w) == nil {
		t.Fatal("captured without the technology")
	}
	w.learn(TechAsteroidCapture)
	plain, dv, err := w.PlanTrip(s, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := (CaptureAsteroid{Ship: s.ID}).apply(w); err != nil {
		t.Fatal(err)
	}
	if !near(s.Asteroid[Metals], 75e6) || !near(s.Asteroid[Silicates], 25e6) || !near(w.Bodies[3].Deposits[0].Amount, 3e12-75e6) {
		t.Fatalf("rock %v, belt %v", s.Asteroid, w.Bodies[3].Deposits)
	}
	if (CaptureAsteroid{Ship: s.ID}).apply(w) == nil {
		t.Error("captured a second asteroid")
	}
	slow, dv2, err := w.PlanTrip(s, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !near(slow.Cruise, plain.Cruise/4) || !near(slow.Accel, plain.Accel/16) || math.Abs(dv2/dv-1) > 1e-6 {
		t.Errorf("with a rock: cruise %g, acceleration %g, delta-v %g; without: %g, %g, %g",
			slow.Cruise, slow.Accel, dv2, plain.Cruise, plain.Accel, dv)
	}
	if err := (MoveShip{Ship: s.ID, Target: 2}).apply(w); err != nil {
		t.Fatal(err)
	}
	w.Bodies[2].Deposits = []Deposit{{Resource: Metals, Amount: 1e9, Access: 4}}
	w.Time = s.Trip.Arrive
	w.moveShips()
	got := map[Deposit]bool{}
	for _, d := range w.Bodies[2].Deposits {
		got[d] = true
	}
	if len(got) != 3 || !got[Deposit{Metals, 75e6 * 0.75, 1}] || !got[Deposit{Silicates, 25e6 * 0.75, 1}] || !got[Deposit{Metals, 1e9, 4}] {
		t.Errorf("deposits after delivery: %v", w.Bodies[2].Deposits)
	}
	if s.Asteroid.Total() != 0 || s.Task.Kind != TaskNone {
		t.Error("the ship still pushes the rock")
	}
	// Mines use up the easy deposit first, then the old one.
	c := &Colony{Body: 2}
	c.mine(&w.Bodies[2], Metals, 100)
	c.mine(&w.Bodies[2], Metals, 1)
	if !near(c.Stock[Metals], 75e6*0.75+1e6/4) {
		t.Errorf("mined %g t", c.Stock[Metals])
	}
}

func TestReleaseAsteroid(t *testing.T) {
	w, s := beltWorld()
	w.learn(TechAsteroidCapture)
	_ = CaptureAsteroid{Ship: s.ID}.apply(w)
	if err := (ReleaseAsteroid{Ship: s.ID}).apply(w); err != nil {
		t.Fatal(err)
	}
	total := 0.0
	for _, d := range w.Bodies[3].Deposits {
		total += d.Amount
	}
	if !near(total, 4e12) || s.Asteroid.Total() != 0 {
		t.Errorf("belt holds %g t, ship %g t", total, s.Asteroid.Total())
	}
}

func TestLoadingTime(t *testing.T) {
	for _, tt := range []struct {
		name      string
		ports     int
		skyhooks  bool
		wantHours float64 // for 400 t
	}{
		{"by hand", 0, false, 96},
		{"one port", 1, false, 9.6},
		{"two ports", 2, false, 4.8},
		{"skyhooks", 1, true, 4.8},
	} {
		w := solarWorld()
		c := &w.Colonies[0]
		c.removeFacilities(Spaceport, c.Count(Spaceport, 0))
		if tt.ports > 0 {
			c.addFacilities(Spaceport, 0, tt.ports)
			c.Facilities[c.row(Spaceport, 0)].Staffed = 1
		}
		if tt.skyhooks {
			w.learn(TechSkyhooks)
		}
		w.launch(c, &w.Classes[1], w.Classes[1].Stats())
		s := &w.Ships[0]
		s.Supplies = 1e6
		if err := (LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: 400}).apply(w); err != nil {
			t.Fatal(err)
		}
		if err := (MoveShip{Ship: s.ID, Target: 2}).apply(w); err != nil {
			t.Fatal(err)
		}
		if got := float64(s.Trip.Depart-w.Time) / float64(Hour); math.Abs(got-tt.wantHours) > 0.01 {
			t.Errorf("%s: departs after %g h, want %g", tt.name, got, tt.wantHours)
		}
		// It waits at the colony, not at the point it will leave from.
		if d := distance(w.ShipPlace(s, w.Time), w.bodyPlace(1, w.Time)); d != 0 {
			t.Errorf("%s: %g m from the colony while loading", tt.name, d)
		}
		at := s.Trip.Depart
		if d := distance(w.ShipPlace(s, at), w.bodyPlace(1, at)); d > 1e6 {
			t.Errorf("%s: departs %g m from the colony", tt.name, d)
		}
	}
}

func TestHullFrames(t *testing.T) {
	w := solarWorld()
	for _, id := range []TechID{TechFusionReactor, TechFusionDrive, TechWarpDrive, TechGasGiantHarvesting, TechCoilguns, TechCompositeArmor, TechMilitaryDoctrine} {
		w.learn(id)
	}
	for _, cl := range StartingClasses() {
		cl.Name += " test"
		if err := w.ValidateClass(&cl); err != nil {
			t.Error(err)
		}
	}
	// 10 t rocket, 8 t reactors, 332 t cargo bays and tanks: 350 t.
	c := ShipClass{Name: "Hauler", Parts: []Part{{CompHull, 2}, {CompThermalRocket, 1}, {CompFissionReactor, 2},
		{CompCargo, 60}, {CompTank, 16}, {CompBulkTank, 5}, {CompAutomationCore, 0}}}
	if n := w.FramesNeeded(&c); n != 3 {
		t.Errorf("needs %d frames, want 3", n)
	}
	w.learn(TechKilometerTrusses)
	if n := w.FramesNeeded(&c); n != 3 { // 2.1
		t.Errorf("with trusses needs %d frames, want 3", n)
	}
	c.Parts[3].Count = 56 // 330 t: 1.98
	if n := w.FramesNeeded(&c); n != 2 {
		t.Errorf("with trusses needs %d frames, want 2", n)
	}
	c.Parts[0].Count = 1
	if w.ValidateClass(&c) == nil {
		t.Error("a class short of frames can be saved")
	}
	if w.fitFrames(&c); c.Frames() != 2 {
		t.Errorf("fitted %d frames, want 2", c.Frames())
	}
}

func TestConstructionModule(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	c.removeFacilities(ConstructionYard, c.Count(ConstructionYard, 0))
	if got := w.constructionYards(c); !near(got, BaseCrew) {
		t.Fatalf("%g yards without any, want %g", got, BaseCrew)
	}
	w.launch(c, &w.Classes[0], w.Classes[0].Stats())
	w.Ships[0].Stats.Yards = 0.2
	if got := w.constructionYards(c); !near(got, BaseCrew+0.2) {
		t.Errorf("%g yards with two modules in orbit, want 0.3", got)
	}
	w.Ships[0].Body = 2
	if got := w.constructionYards(c); !near(got, BaseCrew) {
		t.Errorf("%g yards with the ship elsewhere, want %g", got, BaseCrew)
	}
}

func TestSelfRepair(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Body, s.Stats.HP, s.HP = 2, 100, 50
	w.supplyShips()
	if s.HP != 50 {
		t.Errorf("%g points without a self-healing hull, want 50", s.HP)
	}
	s.Stats.Repair = ShipComponents[CompSelfHealingHull].Repair
	w.supplyShips()
	if !near(s.HP, 55) {
		t.Errorf("%g points after a day, want 55", s.HP)
	}
}

func TestShipbuildingAndExhaust(t *testing.T) {
	w := solarWorld()
	if w.learn(TechOrbitalPrinting); !near(w.ShipBuildDays(300, 1), 200) || !near(w.BuildDays(300, 1), 300) {
		t.Errorf("ship takes %g days, facility %g", w.ShipBuildDays(300, 1), w.BuildDays(300, 1))
	}
	st := w.Classes[0].Stats()
	w.learn(TechMetallicHydrogen)
	if d := w.DriveStats(&st); !near(d.ExhaustVelocity, 1.25*st.ExhaustVelocity) || d.Thrust != st.Thrust {
		t.Errorf("exhaust %g, thrust %g", d.ExhaustVelocity, d.Thrust)
	}
}

func TestHousingFacilities(t *testing.T) {
	w, _ := beltWorld()
	w.Colonies = append(w.Colonies, Colony{ID: 1, Body: 3, Name: "Belt", Type: Habitat, Pops: []Pop{{Species: "human", Size: 1000}}})
	c := &w.Colonies[1]
	add := func(ft FacilityType, p Resource) error { return AddBuildItem{Colony: 1, Type: ft, Product: p}.apply(w) }
	if add(HollowAsteroid, 0) == nil {
		t.Error("hollow asteroid without the technology")
	}
	for _, id := range []TechID{TechAsteroidHollowing, TechInflatableHabitats, TechArcologies, TechONeillCylinders} {
		w.learn(id)
	}
	if err := add(HollowAsteroid, 0); err != nil {
		t.Fatal(err)
	}
	if err := add(ONeillCylinder, Food); err != nil {
		t.Errorf("cylinder in the belt: %v", err)
	}
	w.Bodies[3].Orbit.A = 5 * AU
	if add(ONeillCylinder, Food) == nil {
		t.Error("cylinder too far from the Sun")
	}
	if (AddBuildItem{Colony: 0, Type: HollowAsteroid}).apply(w) == nil {
		t.Error("hollow asteroid on a planet")
	}
	if it := w.categoryItem(c, CatHousing); it.Type != HollowAsteroid {
		t.Errorf("housing in the belt: %v", it.Type)
	}
	if it := w.categoryItem(&w.Colonies[0], CatHousing); it.Type != InflatableHabitat {
		t.Errorf("housing at home: %v", it.Type)
	}
	// The empty stock pays for it: only the belt gets smaller.
	c.Queue[0].Progress = Facilities[HollowAsteroid].Work
	w.construct(c)
	left := w.Bodies[3].Deposits[0].Amount + w.Bodies[3].Deposits[1].Amount
	if c.Count(HollowAsteroid, 0) != 1 || !near(left, 4e12-20e6) || c.capacity(w) != 1e6 {
		t.Errorf("%d built, belt %g t, housing %g", c.Count(HollowAsteroid, 0), left, c.capacity(w))
	}
	c.addFacilities(Arcology, 0, 1)
	c.addFacilities(ONeillCylinder, Food, 1)
	if c.capacity(w) != 61e6 {
		t.Errorf("housing %g, want 61 million", c.capacity(w))
	}
}

func TestONeillCylinder(t *testing.T) {
	const pop = 50e6
	w, c := bareColony(pop, Facility{Type: ONeillCylinder, Product: Food, Count: 1})
	w.produce(c)
	if !near(c.Produced[Food], pop*FoodPerPerson) || c.Short[Food] || c.PowerDemand != 0 {
		t.Errorf("made %g t of food, needs %g; power use %g MW", c.Produced[Food], pop*FoodPerPerson, c.PowerDemand)
	}
}

func TestAutomatedMine(t *testing.T) {
	mine := Facility{Type: AutomatedMine, Product: Metals, Count: 1}
	w, c := bareColony(1e6, mine, Facility{Type: NuclearPlant, Count: 1})
	w.produce(c)
	if !near(c.Produced[Metals], 1e6/2) { // access 2
		t.Errorf("mined %g t, want 500000", c.Produced[Metals])
	}
	w, c = bareColony(1e6, mine)
	if w.produce(c); c.Produced[Metals] != 0 {
		t.Errorf("mined %g t without power", c.Produced[Metals])
	}
}

func TestMissedCoreReturns(t *testing.T) {
	w := testWorld()
	w.Research.Missed[TechSpinHabitats] = true
	w.Research.Missed[TechSpaceElevator] = true
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if got.Research.Missed[TechSpinHabitats] || !got.Research.Missed[TechSpaceElevator] {
		t.Error("only technologies that became core should come back")
	}
}
