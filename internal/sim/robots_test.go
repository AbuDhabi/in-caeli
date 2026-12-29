package sim

import "testing"

// robotWorld is solarWorld with robot armies known and a Goliath in orbit of
// the home world.
func robotWorld() (w *World, home *Colony, s *Ship) {
	w = solarWorld()
	w.learn(TechSwarmRobotics)
	id := warship(w, w.ClassIndex("Goliath army transport")).ID
	return w, &w.Colonies[0], w.Ship(id)
}

// Robot armies are built with industry and take no people (human).
func TestBuildRobotArmy(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	c.Queue = nil
	if applyNow(w, AddRobots{Army: true}) == nil {
		t.Error("robot armies without the technology")
	}
	w.learn(TechSwarmRobotics)
	c.Facilities[Shipyard] = false // they need none
	for range 2 {
		if err := applyNow(w, AddRobots{Army: true}); err != nil {
			t.Fatal(err)
		}
	}
	// It is no facility, also not the one whose number is 0.
	if c.Queue[0].Builds(0) || w.ItemName(&c.Queue[0]) != "robot army" || w.ItemPoints(c.Body, &c.Queue[0]) != robotArmyPoints {
		t.Errorf("queued %q for %g points", w.ItemName(&c.Queue[0]), w.ItemPoints(c.Body, &c.Queue[0]))
	}
	pop, before := c.Population(), w.garrison(c)
	c.Queue[0].Progress = robotArmyPoints - 1
	w.build(c)
	c = &w.Colonies[0]
	if c.RobotArmy != ArmySize || len(c.Queue) != 1 || c.Queue[0].Progress == 0 || c.Population() != pop {
		t.Errorf("%g robots, queue %+v, %d people of %d", c.RobotArmy, c.Queue, c.Population(), pop)
	}
	if got := w.garrison(c) - before; !near(got, armyStrength*ArmySize*w.fort(c)) {
		t.Errorf("a robot army adds %g strength", got)
	}

	// Marines fit anywhere.
	w.addHabitat(StandardHabitat, w.Home, "test")
	h := &w.Colonies[1]
	if applyNow(w, AddRobots{Colony: 1, Army: true}) == nil {
		t.Error("a robot army in a standard habitat")
	}
	if err := applyNow(w, AddRobots{Colony: 1}); err != nil || w.ItemName(&h.Queue[0]) != "robot marine battalion" || w.ItemPoints(h.Body, &h.Queue[0]) != robotMarinePoints {
		t.Fatalf("%v: queue %+v", err, h.Queue)
	}
	h.Queue[0].Progress, h.Pops = robotMarinePoints-1e-9, []Pop{{Species: "human", Size: 1000}}
	w.build(h)
	if h = &w.Colonies[1]; h.RobotMarines != MarineSize || h.RobotArmy != 0 || h.Marines != 0 {
		t.Errorf("%g robot marines, %g in armies, %g marines", h.RobotMarines, h.RobotArmy, h.Marines)
	}
}

// Aboard ships they take the room of an army but no supplies (human).
func TestCarryRobots(t *testing.T) {
	w, c, s := robotWorld()
	if applyNow(w, LoadTroops{Ship: s.ID, Unit: UnitRobotArmy}) == nil {
		t.Error("loaded robots that are not there")
	}
	c.RobotArmy, c.Army = 1.5e6, 2e6
	idle := s.Eaters()
	if err := applyNow(w, LoadTroops{Ship: s.ID, Unit: UnitRobotArmy}); err != nil || s.RobotArmy != 1e6 || c.RobotArmy != 5e5 || s.Army != 0 || c.Army != 2e6 {
		t.Fatalf("%v: %g robots aboard, %g left", err, s.RobotArmy, c.RobotArmy)
	}
	if s.Eaters() != idle || s.People() != int64(s.Crew) || s.Soldiers() != 1e6 {
		t.Errorf("%d eaters, %d without robots; %d people", s.Eaters(), idle, s.People())
	}
	if applyNow(w, LoadTroops{Ship: s.ID, Unit: UnitArmy}) == nil {
		t.Error("an army fits beside the robots")
	}

	// Hunger takes the people aboard, not the robots.
	s.Marines, s.Supplies = 1000, 0
	s.Body = 2 // no colony of ours
	w.supplyShips()
	if s.Marines >= 1000 || s.RobotArmy != 1e6 {
		t.Errorf("starved: %g marines, %g robots", s.Marines, s.RobotArmy)
	}
	s.Body = w.Home

	w.addHabitat(StandardHabitat, w.Home, "test")
	if applyNow(w, LandTroops{Ship: s.ID, Colony: 1}) == nil {
		t.Error("robots in a standard habitat")
	}
	if err := applyNow(w, LandTroops{Ship: s.ID}); err != nil || w.Colonies[0].RobotArmy != 1.5e6 || s.Soldiers() != 0 {
		t.Errorf("%v: %g robots landed", err, w.Colonies[0].RobotArmy)
	}
}

// Robots fight and fall like an army of people.
func TestRobotsFight(t *testing.T) {
	land := func(army, robots float64) (left, garrison float64) {
		w, _ := warWorld()
		c := enemyMars(w)
		c.Pops[0].Size = 4e9
		s := w.Ship(shipAtMars(w, legion))
		s.Army, s.RobotArmy = army, robots
		w.groundStep()
		return s.Soldiers(), w.garrison(c)
	}
	a, ga := land(1e6, 0)
	r, gr := land(0, 1e6)
	if a != r || ga != gr || r >= 1e6 || r == 0 {
		t.Errorf("robots: %g left against %g; people: %g against %g", r, gr, a, ga)
	}

	w := solarWorld()
	c := &w.Colonies[0]
	c.RobotArmy = 1e6
	w.loseGarrison(c, w.garrison(c)/4)
	if c.RobotArmy != 7.5e5 {
		t.Errorf("a quarter fell, %g robots left", c.RobotArmy)
	}
	if c.standDown(); c.RobotArmy != 0 {
		t.Error("robots obey after a conquest")
	}
}

// In a civil war the robots built on the world split like soldiers trained
// there; those from elsewhere stay ours.
func TestRobotsInCivilWar(t *testing.T) {
	begin := func(own, others, held float64) (*World, *Colony) {
		w, _, mars := societyWorld()
		mars.Pops[0].Size = 1e9
		mars.force(UnitRobotArmy).add([]Origin{{mars.ID, own}, {0, others}})
		mars.force(UnitRobotMarines).add([]Origin{{mars.ID, 3000}, {0, 1000}})
		w.startCivilWar(mars, Moralists, held)
		return w, mars
	}
	w, mars := begin(5e6, 3e6, 0.5)
	if cw := mars.CivilWar; cw.RobotArmy != 2e6 || mars.RobotArmy != 6e6 || !near(mars.Offworld(UnitRobotArmy), 0.5) {
		t.Errorf("rebels %g, ours %g, %g of them from elsewhere", cw.RobotArmy, mars.RobotArmy, mars.Offworld(UnitRobotArmy))
	}
	if cw := mars.CivilWar; cw.RobotMarines != 1000 || mars.RobotMarines != 3000 {
		t.Errorf("marines: rebels %g, ours %g", cw.RobotMarines, mars.RobotMarines)
	}
	if g, r := w.GroundDefense(mars), w.RebelStrength(mars); !near(g-r, w.PlayerFactor()*w.fort(mars)*armyStrength*(4e6+2000)) {
		t.Errorf("strengths %g and %g", g, r)
	}
	if err := applyNow(w, SwitchSides{Colony: mars.ID}); err != nil || mars.CivilWar.RobotArmy != 3e6 || mars.RobotArmy != 5e6 {
		t.Errorf("%v: after changing sides rebels %g, ours %g", err, mars.CivilWar.RobotArmy, mars.RobotArmy)
	}
	// Five armies against three of the same strength: about four are left.
	if fightCivilWar(t, w, mars); mars.Owner != 0 || mars.RobotArmy < 3.8e6 || mars.RobotArmy > 4.2e6 {
		t.Errorf("won: owner %d, %g robots", mars.Owner, mars.RobotArmy)
	}
	w, mars = begin(5e6, 0, 0.8)
	if fightCivilWar(t, w, mars); mars.Owner == 0 || mars.RobotArmy == 0 || mars.RobotArmy > 4e6 {
		t.Errorf("lost: owner %d, %g robots", mars.Owner, mars.RobotArmy)
	}
}
