package sim

import (
	"bytes"
	"strings"
	"testing"
)

// ruled gives the species of p traits that let us rule it.
func ruled(p *Polity) {
	p.Species.Psych = [NumPsych]int{Hierarchy: 1}
	p.Info = 1
}

// Every system that aliens hold gets one colony of theirs, once its bodies
// exist, and it fills up like ours.
func TestAlienColonies(t *testing.T) {
	w, p := civWorld(7)
	home := w.NativeColony(p.Home)
	if home == nil || home.Owner != 1 || home.Species != 1 || home.Population() != 1e9 || home.Name != "Far b (Farfolk)" || !home.Has(DefenseLaser) {
		t.Fatalf("home world: %+v", home)
	}
	if w.SurfaceColony(p.Home) != nil || home.Ours() {
		t.Error("taken for a colony of humans")
	}
	w.Systems = append(w.Systems, System{ID: 2, Name: "New", X: 8})
	w.expand(p)
	if n := len(w.Colonies); n != 2 {
		t.Fatalf("%d colonies: one in a system that does not exist yet", n)
	}
	w.EnsureSystem(2)
	if n := len(w.Colonies); n != 3 || w.Colonies[2].Population() != outpostPeople {
		t.Fatalf("%d colonies after the system was generated", n)
	}
	w.settleAll()
	if n := len(w.Colonies); n != 3 {
		t.Errorf("%d colonies: settled twice", n)
	}
	w.Colonies[1].Pops[0].Size = 5e10 // more than fit
	w.growAliens(p)
	if n := w.NativeColony(p.Home).Population(); n != 5e10 || p.Population != n+w.Colonies[2].Population() {
		t.Errorf("%d people, %d in all", n, p.Population)
	}
	if len(w.Fleets) != 1 {
		t.Errorf("%d fleets guard the home world after a month", len(w.Fleets))
	}
	for range 5 {
		w.growAliens(p)
	}
	if len(w.Fleets) != homeFleets {
		t.Errorf("%d fleets guard the home world", len(w.Fleets))
	}
}

// Aliens who can be ruled join us with their world; others fight on until the
// last of them is dead, and then the world is free.
func TestConquest(t *testing.T) {
	w, p := civWorld(7)
	ruled(p)
	p.Contact = Contacted
	w.startWar(p)
	c := w.NativeColony(p.Home)
	w.capture(c, 0)
	if c.Owner != 0 || c.Species != 1 || p.War || len(p.Systems) != 0 {
		t.Fatalf("owner %d, war %v, systems %v", c.Owner, p.War, p.Systems)
	}
	for _, name := range []string{"ruled by another species", "no humans on their world"} {
		if partLoyal(w, c, name) >= 0 {
			t.Errorf("no loyalty lost: %s", name)
		}
	}
	// A colony of humans beside theirs, each with its own people.
	id := shipAtMars(w, ark)
	w.Ship(id).Body = c.Body
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	c = w.NativeColony(c.Body)
	if h := w.SurfaceColony(c.Body); h == nil || h == c || h.Species != 0 {
		t.Fatal("no human colony beside theirs")
	}
	if partLoyal(w, c, "no humans on their world") != 0 {
		t.Error("they still miss humans")
	}
	if err := applyNow(w, Mobilize{Colony: c.ID}); err != nil {
		t.Errorf("no soldiers of theirs: %v", err)
	}
	for range 400 {
		w.Tick()
	}

	w, p = civWorld(7)
	ruled(p)
	p.Species.Psych[Xenophobia] = 2
	p.Contact = Contacted
	w.startWar(p)
	c = w.NativeColony(p.Home)
	w.capture(c, 0)
	if c.Owner != 1 || !c.Defiant || !p.War || w.garrison(c) == 0 {
		t.Fatalf("owner %d, defiant %v, war %v", c.Owner, c.Defiant, p.War)
	}
	c.kill(c.Population())
	w.groundStep()
	if w.NativeColony(c.Body) != nil || p.War || len(p.Systems) != 0 {
		t.Error("the dead still hold their world")
	}
	w.Ships = append(w.Ships, Ship{ID: 9})
	for range 24 * 32 {
		w.Tick()
	}
	if len(w.Colonies) != 2 || w.Colonies[1].Owner != noOwner {
		t.Error("the colony that is gone came back")
	}
}

func partLoyal(w *World, c *Colony, name string) float64 {
	for _, p := range w.LoyaltyBreakdown(c) {
		if p.Name == name {
			return p.Value
		}
	}
	return 0
}

// A world is much bigger than a habitat, which bombardment destroys for good.
func TestStrike(t *testing.T) {
	w := solarWorld()
	w.addHabitat(StandardHabitat, w.Home, "test")
	home, habitat := &w.Colonies[0], &w.Colonies[1]
	habitat.addPeople(1e5)
	people := home.Population()
	home.Infrastructure = 1e10
	w.strike(home, 1000, 0, "x")
	if want := 1e10 * (1 - 1000/bombardWorld); !near(home.Infrastructure, want) {
		t.Errorf("infrastructure %g, want %g", home.Infrastructure, want)
	}
	if lost := people - home.Population(); lost < bombardCivilians*1000 || float64(lost) > 0.01*float64(people) {
		t.Errorf("a day of 1000 firepower points killed %d of %d", lost, people)
	}
	for range 10 {
		w.strike(habitat, 1000, 0, "x")
	}
	if !near(habitat.Damage, 0.5) || habitat.maxPeople(w) != 5e4 || habitat.Population() > 5e4 {
		t.Errorf("damage %g, %d people", habitat.Damage, habitat.Population())
	}
	w.buildInfrastructure(habitat, 0.25*Habitats[StandardHabitat].Points)
	if !near(habitat.Damage, 0.25) {
		t.Errorf("damage %g after repairs", habitat.Damage)
	}
	for range 16 {
		w.strike(habitat, 1000, 0, "x")
	}
	if habitat.Owner != noOwner || len(w.OwnColonies(w.Home)) != 1 {
		t.Error("the habitat still stands")
	}
	for range 48 {
		w.Tick()
	}
}

// Aliens at war bombard a colony without a warship in orbit, under fire of its
// laser or not, and ours do the same to theirs.
func TestBombardmentBothWays(t *testing.T) {
	w, _ := warWorld()
	c := &w.Colonies[0]
	only(c, DefenseLaser)
	w.Fleets = []Fleet{testFleet(w.Home)}
	s := warship(w, sentinel)
	people := c.Population()
	if w.groundStep(); c.Population() != people {
		t.Error("bombarded past a warship")
	}
	s.Body = 2
	if w.groundStep(); c.Population() >= people || c.Owner != 0 {
		t.Error("not bombarded")
	}

	w, p := warWorld()
	n := w.NativeColony(p.Home)
	s = warship(w, sentinel)
	s.Body, s.Bombs = p.Home, BombardAll
	s.Stats.HP, s.HP = 1e9, 1e9
	people = n.Population()
	w.combatStep()
	for range 3 {
		w.combatStep()
	}
	if s.HP == 1e9 || n.LaserDamage == 0 {
		t.Errorf("no duel with the defense laser: %g hit points, %g damage", s.HP, n.LaserDamage)
	}
	if w.groundStep(); n.Population() >= people {
		t.Error("the defense laser prevents bombardment")
	}
}

// We learn about a species by being there; then we can talk, unless it makes no
// agreements.
func TestInformation(t *testing.T) {
	months := func(edit func(w *World, p *Polity, s *Ship)) int {
		w, p := civWorld(6)
		s := warship(w, sentinel)
		s.Body, p.Contact = 1, Found
		edit(w, p, s)
		for m := range 100 {
			if p.Info >= 1 {
				return m
			}
			w.study(p)
		}
		return 100
	}
	far := months(func(w *World, p *Polity, s *Ship) {})
	system := months(func(w *World, p *Polity, s *Ship) { s.Body = w.Systems[1].FirstBody })
	orbit := months(func(w *World, p *Polity, s *Ship) { s.Body = p.Home })
	hail := months(func(w *World, p *Polity, s *Ship) { s.Body, p.Hail = p.Home, true })
	silent := months(func(w *World, p *Polity, s *Ship) { s.Body, s.Silent = p.Home, &Silence[Ship]{} })
	if far != 100 || silent != 100 || !(hail < orbit && orbit < system && system < 100) {
		t.Errorf("months: far %d, out of contact %d, in the system %d, in orbit %d, calling %d", far, silent, system, orbit, hail)
	}
	p := &Polity{Level: 6, Info: 1}
	if p.CanTalk() != nil {
		t.Error("no diplomacy with full information")
	}
	for i, v := range map[int]int{Xenophobia: 2, Sociality: -2} {
		p.Species.Psych = [NumPsych]int{}
		p.Species.Psych[i] = v
		if p.CanTalk() == nil {
			t.Errorf("trait %d at %d: they talk", i, v)
		}
	}
}

// Uplift takes a human colony on their world and its research, and leaves a
// species that can be ruled.
func TestUplift(t *testing.T) {
	w, p := civWorld(4)
	p.Contact, p.Info = Found, 1
	p.Species.Psych = [NumPsych]int{Xenophobia: 2, Sociality: -1}
	if applyNow(w, SetUplift{Polity: 1, On: true}) == nil {
		t.Fatal("uplift from afar")
	}
	id := shipAtMars(w, ark)
	w.Ship(id).Body = p.Home
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	if err := applyNow(w, SetUplift{Polity: 1, On: true}); err != nil {
		t.Fatal(err)
	}
	h := w.SurfaceColony(p.Home)
	if got := w.upliftStep(); len(got) != 1 || got[0] != h.ID {
		t.Errorf("colonies at work: %v", got)
	}
	if plain := UpliftCost(&Polity{Level: 5}); UpliftCost(p) <= plain {
		t.Error("a primitive, fearful species costs no more")
	}
	p.Uplift = UpliftCost(p)
	w.upliftStep()
	c := w.NativeColony(h.Body)
	if c.Owner != 0 || w.CanRule(c) != nil || c.GrudgeUntil != 0 || p.Uplifting || len(p.Systems) != 0 {
		t.Errorf("after the uplift: owner %d, %v", c.Owner, w.CanRule(c))
	}
}

// The reason why a species cannot be ruled fits how its hierarchy is described.
func TestCanRuleHierarchy(t *testing.T) {
	w, p := civWorld(4)
	p.Info = 1
	for v, want := range map[int]string{-2: "know no rank", -1: "know no rank", 0: "too little sense of rank", 1: "", 2: ""} {
		p.Species.Psych = [NumPsych]int{Hierarchy: v}
		err := w.CanRule(w.NativeColony(p.Home))
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("hierarchy %d: %v, want %q", v, err, want)
		}
	}
}

func TestLimit(t *testing.T) {
	w, p := civWorld(5)
	if w.Limit(p) != "" {
		t.Error(w.Limit(p))
	}
	w.Bodies[p.Home].Mass = 3 * EarthMass
	if !strings.Contains(w.Limit(p), "rockets") {
		t.Error("rockets leave a heavy world")
	}
	p.Level = 6
	if w.Limit(p) != "" {
		t.Error("spacefarers cannot reach space")
	}
}

// Alien warships follow the rules of ours.
func TestAlienDesigns(t *testing.T) {
	w := solarWorld()
	for i := range Techs {
		w.Research.Known[i] = true
	}
	for _, p := range []Polity{{Level: 6}, {Level: 7}, {Level: 7, TechLead: 200}} {
		p.Species.Name = "Farfolk"
		cl := alienClass(&p)
		st := cl.Stats()
		if err := cl.validate(w); err != nil {
			t.Errorf("%s: %v", cl.Name, err)
		}
		if st.PowerUse > st.Reactor {
			t.Errorf("%s: uses %g W of %g", cl.Name, st.PowerUse, st.Reactor)
		}
		if n := solarWorld().HullsNeeded(&cl); n != cl.Count(CompHull) {
			t.Errorf("%s: %d hulls, needs %d", cl.Name, cl.Count(CompHull), n)
		}
		if st.Crew > st.Berths {
			t.Errorf("%s: %d crew, %d berths", cl.Name, st.Crew, st.Berths)
		}
		t.Logf("%s: attack %g, HP %g", cl.Name, st.Attack, st.HP)
	}
}

// Saves from before aliens had colonies get them on loading.
func TestOldAliensSettle(t *testing.T) {
	w, p := civWorld(7)
	p.Contact, p.Population = Contacted, 3e12
	w.Colonies = w.Colonies[:1]
	f := newFleet(p)
	f.Stats = ClassStats{}
	w.Fleets = []Fleet{f}
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Colonies) != 2 || got.Colonies[1].Population() != 2e10 || got.Polities[0].Info != 1 {
		t.Errorf("%d colonies, information %g", len(got.Colonies), got.Polities[0].Info)
	}
	if got.Fleets[0].Stats != newFleet(p).Stats {
		t.Error("the old fleet has no design")
	}
}

// Bombarding the last people of a polity ends it and the war, whatever their
// species, and it never comes back.
func TestBombardedToExtinction(t *testing.T) {
	for _, name := range []string{"aliens", "humans"} {
		w, p := warWorld()
		c := w.NativeColony(p.Home)
		if name == "humans" {
			w.endWar(p)
			c = enemyMars(w)
			p = w.polity(c.Owner)
		}
		s := warship(w, sentinel)
		s.Body, s.Bombs, s.Stats.Attack, s.Stats.HP, s.HP = c.Body, BombardAll, 1e9, 1e12, 1e12
		w.Fleets = nil
		for range 30 {
			w.groundStep()
		}
		if !c.Gone() || !p.Gone() || p.War || w.Wars() != 0 {
			t.Fatalf("%s: colony of %d with %d people, polity gone %v, at war %v", name, c.Owner, c.Population(), p.Gone(), p.War)
		}
		p.Attitude, p.Relation = Hostile, -100
		for range 2000 {
			w.warStep()
		}
		if p.War || w.fleetCount(p.ID) != 0 {
			t.Errorf("%s: at war again %v, %d fleets", name, p.War, w.fleetCount(p.ID))
		}

		// A save in which they did it anyway.
		p.War = true
		var buf bytes.Buffer
		if err := w.Save(&buf); err != nil {
			t.Fatal(err)
		}
		got, err := Load(&buf)
		if err != nil {
			t.Fatal(err)
		}
		if got.Wars() != 0 {
			t.Errorf("%s: still at war after loading", name)
		}
	}
}

// What machines hold and terraformers without people are no empty worlds.
func TestEmptyEnemyColoniesKept(t *testing.T) {
	for name, edit := range map[string]func(c *Colony){
		"machines":    func(c *Colony) { c.Machines = 100 },
		"terraformer": func(c *Colony) { c.Outpost = true },
		"soldiers":    func(c *Colony) { c.Marines = 100 },
	} {
		w, _ := warWorld()
		c := enemyMars(w)
		c.Pops = nil
		edit(c)
		if w.groundStep(); c.Gone() {
			t.Errorf("%s: gone", name)
		}
	}
}
