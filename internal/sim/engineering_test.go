package sim

import (
	"math"
	"testing"
)

// beltWorld is solarWorld with an asteroid belt, body 3, and a manned tug there.
func beltWorld() (*World, *Ship) {
	w := solarWorld()
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Belt", Kind: KindAsteroidBelt, Parent: 0, Orbit: Orbit{A: 2.7 * AU, GM: SolarGM},
		Richness: 1})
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
	if s.Asteroid != KindAsteroidBelt {
		t.Fatalf("rock from %v", s.Asteroid)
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
	w.Time = s.Trip.Arrive
	w.moveShips()
	if want := 0.005 * marsArea; !near(w.Bodies[2].Water, want) || w.Bodies[2].Terraform == nil {
		t.Errorf("water after an asteroid: %g, want %g", w.Bodies[2].Water, want)
	}
	if s.Asteroid != 0 || s.Task.Kind != TaskNone {
		t.Error("the ship still pushes the rock")
	}
	s.Asteroid = KindCometBelt
	w.deliverAsteroid(s)
	if want := 0.025 * marsArea; !near(w.Bodies[2].Water, want) {
		t.Errorf("water after a comet: %g, want %g", w.Bodies[2].Water, want)
	}
}

func TestReleaseAsteroid(t *testing.T) {
	w, s := beltWorld()
	w.learn(TechAsteroidCapture)
	_ = CaptureAsteroid{Ship: s.ID}.apply(w)
	if err := (ReleaseAsteroid{Ship: s.ID}).apply(w); err != nil {
		t.Fatal(err)
	}
	if s.Asteroid != 0 || s.Task.Kind != TaskNone {
		t.Errorf("still pushes %v, task %v", s.Asteroid, s.Task)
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
	// 10 t rocket, 8 t reactors, 332 t tanks: 350 t.
	c := ShipClass{Name: "Hauler", Parts: []Part{{CompHull, 2}, {CompThermalRocket, 1}, {CompFissionReactor, 2},
		{CompTank, 166}, {CompBulkTank, 5}, {CompAutomationCore, 0}}}
	if n := w.FramesNeeded(&c); n != 3 {
		t.Errorf("needs %d frames, want 3", n)
	}
	w.learn(TechKilometerTrusses)
	if n := w.FramesNeeded(&c); n != 3 { // 2.1
		t.Errorf("with trusses needs %d frames, want 3", n)
	}
	c.Parts[3].Count = 156 // 330 t: 1.98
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
	own := w.IndustryPoints(c)
	if got := w.BuildPoints(c); got != own {
		t.Fatalf("%g points without modules, want %g", got, own)
	}
	w.launch(c, &w.Classes[0], w.Classes[0].Stats())
	w.Ships[0].Stats.Build = 4
	if got := w.BuildPoints(c); !near(got, own+4) {
		t.Errorf("%g points with two modules in orbit, want %g", got, own+4)
	}
	w.learn(TechSwarmRobotics)
	if got := w.BuildPoints(c); !near(got, own+8) {
		t.Errorf("%g points with swarm robotics, want %g", got, own+8)
	}
	w.Ships[0].Body = 2
	if got := w.BuildPoints(c); !near(got, own) {
		t.Errorf("%g points with the ship elsewhere, want %g", got, own)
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

func TestMetallicHydrogen(t *testing.T) {
	w := solarWorld()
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
	add := func(ft FacilityType) error { return AddBuildItem{Colony: 1, Type: ft}.apply(w) }
	if add(HollowAsteroid) == nil {
		t.Error("hollow asteroid without the technology")
	}
	for _, id := range []TechID{TechAsteroidHollowing, TechInflatableHabitats, TechArcologies, TechONeillCylinders} {
		w.learn(id)
	}
	if err := add(HollowAsteroid); err != nil {
		t.Fatal(err)
	}
	if err := add(ONeillCylinder); err != nil {
		t.Errorf("cylinder in the belt: %v", err)
	}
	w.Bodies[3].Orbit.A = 5 * AU
	if add(ONeillCylinder) == nil {
		t.Error("cylinder too far from the Sun")
	}
	if (AddBuildItem{Colony: 0, Type: HollowAsteroid}).apply(w) == nil {
		t.Error("hollow asteroid on a planet")
	}
	if ft := w.housingType(c); ft != HollowAsteroid {
		t.Errorf("housing in the belt: %v", ft)
	}
	if (AddBuildItem{Colony: 0, Type: InflatableHabitat}).apply(w) == nil {
		t.Error("housing on a planet, where people live on the surface")
	}
	w.startJobs(c)
	c.Queue[0].Progress = Facilities[HollowAsteroid].Points
	w.build(c)
	if c.Count(HollowAsteroid) != 1 || c.capacity(w) != 1e6 {
		t.Errorf("%d built, housing %g", c.Count(HollowAsteroid), c.capacity(w))
	}
	c.addFacilities(Arcology, 1)
	c.addFacilities(ONeillCylinder, 1)
	if c.capacity(w) != 61e6 {
		t.Errorf("housing %g, want 61 million", c.capacity(w))
	}
}
