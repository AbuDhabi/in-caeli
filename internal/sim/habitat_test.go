package sim

import (
	"slices"
	"testing"
)

// mason is the index of the construction ship in StartingClasses.
const mason = 8

// TestHabitatsMatchDocs checks the habitat table against
// docs/design/ships.md.
func TestHabitatsMatchDocs(t *testing.T) {
	rows := docRows(t, "## Orbital habitats", "## Fuel")
	if len(rows) != int(NumColonyTypes)-1 {
		t.Fatalf("%d habitats in the docs, %d in the code", len(rows), NumColonyTypes-1)
	}
	people := map[string]float64{"100 000": 1e5, "1 million": 1e6, "10 million": 1e7, "10 billion": 1e10}
	for i, r := range rows {
		h := Habitats[i+1]
		if h.People != people[r[2]] {
			t.Errorf("%s: %g people, docs say %s", h.Name, h.People, r[2])
		}
		if h.Points != number(t, r[3]) {
			t.Errorf("%s: %g points, docs say %s", h.Name, h.Points, r[3])
		}
		if h.Mass != number(t, r[4])*tonne {
			t.Errorf("%s: %g kg, docs say %s t", h.Name, h.Mass, r[4])
		}
	}
}

// TestHabitatPlaces checks where each type can be built and where it
// is free.
func TestHabitatPlaces(t *testing.T) {
	w := solarWorld()
	for _, tt := range []struct {
		typ         ColonyType
		orbit, free bool // can be built outside belts; costs nothing in one
	}{
		{StandardHabitat, true, false},
		{RotatingHabitat, true, false},
		{InflatableHabitat, true, false},
		{AsteroidHabitat, false, true},
		{ONeillCylinder, true, true},
		{McKendreeCylinder, true, true},
	} {
		w.Research.Known[Habitats[tt.typ].Tech] = false
		if w.SuitsHabitat(tt.typ, 2) == nil {
			t.Errorf("%v without its technology", tt.typ)
		}
		w.learn(Habitats[tt.typ].Tech)
		for _, k := range []BodyKind{KindRocky, KindGasGiant, KindStar, KindAsteroidBelt, KindCometBelt} {
			w.Bodies[2].Kind = k
			if err := w.SuitsHabitat(tt.typ, 2); (err == nil) != (tt.orbit || k.IsBelt()) {
				t.Errorf("%v at a %v: %v", tt.typ, k, err)
			}
			if got := w.FreeHabitat(tt.typ, 2); got != (tt.free && k.IsBelt()) {
				t.Errorf("%v at a %v: free %v", tt.typ, k, got)
			}
		}
	}
}

// TestShipyardBuildsHabitats checks that a shipyard adds empty habitats at
// its body, several of them, at the speed of ships.
func TestShipyardBuildsHabitats(t *testing.T) {
	w := solarWorld()
	home := w.Colonies[0].ID
	w.learn(TechSpinHabitats)
	order := AddHabitatOrder{Colony: home, Type: RotatingHabitat}
	for range 2 {
		if err := w.Apply(order); err != nil {
			t.Fatal(err)
		}
	}
	q := w.Colonies[0].Queue
	q[0].Progress, q[1].Progress = 250000-1, 250000-1
	w.build(&w.Colonies[0])
	if len(w.Colonies) != 3 || len(w.Colonies[0].Queue) != 0 {
		t.Fatalf("%d colonies, queue %+v", len(w.Colonies), w.Colonies[0].Queue)
	}
	earth := w.Bodies[w.Home].Name
	for i, c := range w.Colonies[1:] {
		if c.Type != RotatingHabitat || c.Body != w.Home || c.Population() != 0 || c.Name != earth+" habitat "+string(rune('1'+i)) {
			t.Errorf("habitat %+v", c)
		}
	}
	if w.Capital().ID != home || w.OwnColonies(w.Home)[0].ID != home {
		t.Error("a habitat took the capital's place")
	}
	if err := w.Apply(RenameBody{Body: w.Home, Name: "Terra"}); err != nil || w.Colonies[0].Name != "Terra" || w.Colonies[2].Name != "Terra habitat 2" {
		t.Errorf("renamed: %v, %q and %q", err, w.Colonies[0].Name, w.Colonies[2].Name)
	}
	w.Colonies[0].Facilities[Shipyard] = false
	if w.Apply(order) == nil {
		t.Error("habitat ordered without a shipyard")
	}
	runDays(w, 40) // empty habitats run without trouble
	if c := w.Colonies[1]; c.Population() != 0 || c.Unrest != Calm {
		t.Errorf("after 40 days %+v", c)
	}
}

// TestFreeHabitats checks that habitats made from a belt's rock take their
// full time, one after the other, and no points from the other projects.
func TestFreeHabitats(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	w.Bodies[c.Body].Kind = KindAsteroidBelt
	c.Type = RotatingHabitat // no infrastructure, so every day is alike
	day := w.IndustryPoints(c)
	c.Queue = []BuildItem{{Habitat: AsteroidHabitat}, {Habitat: AsteroidHabitat}, {Type: AutomatedMine}, {Habitat: RotatingHabitat}}
	mine := w.ItemPoints(c.Body, &c.Queue[2]) / day
	want := []float64{250000 / day, 500000 / day, mine, mine + 250000/day}
	for i, got := range w.QueueDays(c) {
		if !near(got, want[i]) {
			t.Errorf("project %d done after %g days, want %g", i, got, want[i])
		}
	}
	w.build(c)
	if q := c.Queue; !near(q[0].Progress, day) || q[1].Progress != 0 || !near(q[2].Progress, day) || q[3].Progress != 0 {
		t.Errorf("after a day %+v", q)
	}
	c.Queue[0].Progress = 250000 - day/2
	w.build(c)
	if q := w.Colonies[0].Queue; len(w.Colonies) != 2 || w.Colonies[1].Type != AsteroidHabitat || len(q) != 3 || q[0].Progress != 0 || !near(q[1].Progress, 2*day) {
		t.Errorf("%d colonies, queue %+v", len(w.Colonies), q)
	}
}

// constructionWorld has a construction ship at body 2, which has kind k.
func constructionWorld(k BodyKind) (*World, *Ship) {
	w := solarWorld()
	w.learn(TechLifeSupport)
	w.Bodies[2].Kind = k
	return w, w.Ship(shipAtMars(w, mason))
}

// TestConstructionShip checks the queue of a construction ship: what it
// makes a day, that it stops under way, and what it can build where.
func TestConstructionShip(t *testing.T) {
	w, s := constructionWorld(KindGasGiant)
	if got := w.ShipBuildPoints(s); !near(got, 2*w.Modifier(ModIndustry)) {
		t.Errorf("%g points a day", got)
	}
	w.learn(TechSwarmRobotics)
	day := w.ShipBuildPoints(s)
	if !near(day, 4*w.Modifier(ModIndustry)) {
		t.Errorf("%g points a day with swarm robotics", day)
	}
	if err := applyNow(w, AddHabitatOrder{Ship: s.ID, Type: StandardHabitat}); err != nil {
		t.Fatal(err)
	}
	if applyNow(w, AddShipOrder{Ship: s.ID, Class: 0}) == nil {
		t.Error("a crewed ship ordered where nobody lives")
	}
	if applyNow(w, AddHabitatOrder{Ship: s.ID, Type: AsteroidHabitat}) == nil {
		t.Error("asteroid habitat ordered at a giant")
	}
	speed := w.Modifier(ModShipbuilding)
	if w.shipsBuild(); !near(s.Queue[0].Progress, day*speed) {
		t.Errorf("%g points after a day, want %g", s.Queue[0].Progress, day*speed)
	}
	s.Trip = &Trip{}
	if w.shipsBuild(); !near(s.Queue[0].Progress, day*speed) {
		t.Error("built under way")
	}
	s.Trip = nil
	s.Queue[0].Progress = 150000 - day/2
	w.shipsBuild()
	c := w.ownAt(2, nil)
	if c == nil || c.Type != StandardHabitat || len(s.Queue) != 0 || len(w.OwnColonies(w.Home)) != 1 {
		t.Fatalf("no habitat: %+v", w.Colonies)
	}

	// Automated ships come without a colony, but with nobody aboard, no fuel
	// and full supplies. Others take their people from a colony there.
	w.learn(TechAutonomousProbes)
	w.Classes = append(w.Classes, fitted(w, Part{CompThermalRocket, 4}, Part{CompTank, 40}, Part{CompAutomation, 1}, Part{CompPassenger, 1}, Part{CompReactor, 1}))
	auto := len(w.Classes) - 1
	id := s.ID
	build := func(class int) *Ship {
		t.Helper()
		if err := applyNow(w, AddShipOrder{Ship: id, Class: class}); err != nil {
			t.Fatal(err)
		}
		w.Ship(id).Queue[0].Progress = 1e9
		w.shipsBuild()
		return &w.Ships[len(w.Ships)-1]
	}
	if n := build(auto); n.ID == id || n.Colonists != 0 || n.Propellant != 0 || n.Supplies != n.Stats.Supplies || n.Body != 2 {
		t.Errorf("automated ship %+v", n)
	}
	c.addPeople(50000)
	c.Facilities[Refinery] = true
	if n := build(0); n.Crew != n.Stats.Crew || n.Propellant != n.Stats.Propellant || c.Population() != 50000-int64(n.Crew) {
		t.Errorf("crewed ship %+v, %d people left", n, c.Population())
	}

	// The queue can be edited, and an enemy fleet stops the work.
	w.Ship(id).Queue = []BuildItem{{Habitat: StandardHabitat}, {Ship: true}}
	if err := applyNow(w, MoveBuildItem{Ship: id, From: 1, To: 0}); err != nil || !w.Ship(id).Queue[0].Ship {
		t.Errorf("move: %v", err)
	}
	if err := applyNow(w, RemoveBuildItem{Ship: id, Index: 0}); err != nil || len(w.Ship(id).Queue) != 1 {
		t.Errorf("remove: %v", err)
	}
	w.Polities = []Polity{{ID: 1, War: true}}
	w.Fleets = []Fleet{{Polity: 1, Body: 2, HP: 1}}
	if w.ShipBuildPoints(w.Ship(id)) != 0 {
		t.Error("built next to an enemy fleet")
	}
}

// TestGiantDepot checks that a habitat with a refinery at a giant supplies
// helium-3, and that colonies share a body's services.
func TestGiantDepot(t *testing.T) {
	w := solarWorld()
	s := w.Ship(shipAtMars(w, 2)) // a warp scout
	w.Bodies[2].Kind = KindIceGiant
	w.addHabitat(StandardHabitat, 2, "test")
	w.addHabitat(StandardHabitat, 2, "test")
	s.Propellant, s.Supplies = 0, 0
	if w.service(s); s.WarpFuel != 0 || s.Propellant != 0 || s.Supplies != s.Stats.Supplies {
		t.Errorf("without a refinery %g t of helium-3, %g kg, %g person-days", s.WarpFuel, s.Propellant, s.Supplies)
	}
	w.Colonies[2].Facilities[Refinery] = true // the second one
	if w.service(s); s.WarpFuel != s.Stats.WarpFuel || s.Propellant != s.Stats.Propellant {
		t.Errorf("with one %g t of helium-3, %g kg", s.WarpFuel, s.Propellant)
	}
}

// TestMoveAtBody checks that an empty habitat fills from the world below it:
// 0.5% of the source's people a month, up to its room, and only between
// colonies with the marks.
func TestMoveAtBody(t *testing.T) {
	w := solarWorld()
	w.addHabitat(StandardHabitat, w.Home, "test")
	w.addHabitat(StandardHabitat, 2, "test") // elsewhere
	home, habitat, far := &w.Colonies[0], &w.Colonies[1], &w.Colonies[2]
	home.Stability = 80
	home.Pops[0].Size = 4e6
	habitat.Migration, far.Migration = MigrationDestination, MigrationDestination
	if w.migrate(); habitat.Population() != 0 {
		t.Error("people left a colony that is no source")
	}
	home.Migration = MigrationSource
	if w.migrate(); habitat.Population() != 20000 || home.Population() != 4e6-20000 || far.Population() != 0 {
		t.Errorf("%d moved, %d stayed, %d elsewhere", habitat.Population(), home.Population(), far.Population())
	}
	for range 10 {
		w.migrate()
	}
	if habitat.Population() != 1e5 {
		t.Errorf("%d people in a habitat for 100 000", habitat.Population())
	}
	habitat.Pops, home.Blockaded = nil, true
	if w.migrate(); habitat.Population() != 0 {
		t.Error("people moved during a blockade")
	}
}

// TestSharedOrbit checks war at a body with several colonies: lasers shield
// all of them, and troops take the biggest first.
func TestSharedOrbit(t *testing.T) {
	w := solarWorld()
	w.addHabitat(StandardHabitat, w.Home, "test")
	home, habitat := &w.Colonies[0], &w.Colonies[1]
	habitat.addPeople(1000)
	habitat.Facilities[DefenseLaser] = true
	w.Polities = []Polity{{ID: 1, Name: "Foe", War: true, Contact: Contacted, Level: 7}}
	w.Fleets = []Fleet{{Polity: 1, Body: w.Home, Target: NoBody, HP: 1e9, Marines: 1e12}}
	w.groundStep()
	if home.Owner != 0 || !home.Blockaded || !habitat.Blockaded {
		t.Fatal("landed under a defense laser, or no blockade")
	}
	habitat.Facilities[DefenseLaser] = false
	if w.groundStep(); home.Owner != 1 || habitat.Owner != 0 {
		t.Errorf("owners %d and %d after a landing", home.Owner, habitat.Owner)
	}
	if w.enemyAt(w.Home) != home || w.ownAt(w.Home, nil) != habitat {
		t.Error("wrong colonies found by side")
	}
	if !slices.Equal(w.OwnColonies(w.Home), []*Colony{habitat}) {
		t.Error("lost colony still ours")
	}
}
