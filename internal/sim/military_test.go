package sim

import (
	"bytes"
	"math"
	"slices"
	"testing"
)

// testFleet is a fresh alien fleet at body b.
func testFleet(b BodyID) Fleet {
	return Fleet{Polity: 1, Name: "test fleet", Attack: fleetSize, HP: fleetSize * fleetHPPerPoint, Body: b, Target: NoBody}
}

// enemyMars adds a colony of 10 million on Mars that has seceded and is at
// war with the player, and returns it.
func enemyMars(w *World) *Colony {
	w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e7}}})
	c := &w.Colonies[1]
	w.secede(c)
	w.startWar(w.polity(c.Owner))
	return c
}

// TestMilitaryNotNameOnly checks that every Military technology unlocks
// something that exists in the game.
func TestMilitaryNotNameOnly(t *testing.T) {
	// Actions whose rules the tests below cover.
	actions := []string{"trained landing troops", "distributed command", "orbital bombardment"}
	for _, id := range Lines[Military] {
		for _, e := range Techs[id].Effects {
			ok := true
			switch e.Kind {
			case UnlockComponent:
				ok = slices.ContainsFunc(ShipComponents[:], func(c Component) bool { return c.Name == e.Name && c.Tech == id })
			case UnlockPolicy:
				ok = slices.ContainsFunc(Policies[:], func(p PolicyInfo) bool { return p.Name == e.Name })
			case UnlockAction:
				ok = slices.Contains(actions, e.Name)
			}
			if !ok {
				t.Errorf("%s: %q does nothing", Techs[id].Name, e.Name)
			}
		}
	}
	if Techs[TechCompositeArmor].Core {
		t.Error("composite armor is core")
	}
}

func TestMilitaryFacilitiesLocked(t *testing.T) {
	for _, tc := range []struct {
		facility FacilityType
		tech     TechID
	}{{Minefield, TechMinefields}, {LaserBattery, TechGroundLasers}, {OrbitalFortress, TechOrbitalFortresses}} {
		w := solarWorld()
		if w.FacilityAvailable(tc.facility) {
			t.Errorf("%v available from the start", tc.facility)
		}
		w.learn(tc.tech)
		if err := applyNow(w, AddBuildItem{Type: tc.facility}); err != nil {
			t.Errorf("%v after its technology: %v", tc.facility, err)
		}
	}
}

func TestEmplacementAttack(t *testing.T) {
	for _, tc := range []struct {
		name      string
		facility  FacilityType
		decadence float64
		loyalty   float64
		command   bool // distributed command is known
		want      float64
	}{
		{"defense", Defense, 0, 100, false, 100},
		{"decadent defense", Defense, 1, 100, false, 50},
		{"disloyal defense", Defense, 0, 0, false, 50},
		{"disloyal defense, distributed command", Defense, 0, 0, true, 100},
		{"lasers", LaserBattery, 1, 0, false, 400},
		{"fortresses", OrbitalFortress, 1, 0, false, 1000},
	} {
		w := solarWorld()
		c := &w.Colonies[0]
		c.removeFacilities(Defense, c.Count(Defense, 0))
		c.addFacilities(tc.facility, 0, 2)
		c.Decadence = tc.decadence
		w.Politics.Factions[MilitaryFaction].Loyalty = tc.loyalty
		w.Research.Known[TechDistributedCommand] = tc.command
		if got := w.emplacementAttack(c); !near(got, tc.want) {
			t.Errorf("%s: firepower %g, want %g", tc.name, got, tc.want)
		}
	}
}

func TestDefenseHitOrder(t *testing.T) {
	w, _ := warWorld()
	c := &w.Colonies[0]
	c.removeFacilities(Defense, c.Count(Defense, 0))
	for _, f := range []FacilityType{Defense, LaserBattery, OrbitalFortress} {
		c.addFacilities(f, 0, 1)
	}
	s := warship(w, sentinel)
	f := testFleet(w.Home)
	f.Attack, f.HP = 1000, 1e12
	w.Fleets = []Fleet{f}
	// 10 hours of 1000 fell the fortress, then half an hour each.
	for _, want := range []struct{ hours, fortress, laser, defense int }{{9, 1, 1, 1}, {1, 0, 1, 1}, {1, 0, 0, 0}} {
		for range want.hours {
			w.combatStep()
		}
		got := [3]int{c.Count(OrbitalFortress, 0), c.Count(LaserBattery, 0), c.Count(Defense, 0)}
		if got != [3]int{want.fortress, want.laser, want.defense} || s.HP != s.Stats.HP {
			t.Fatalf("fortress, laser, defense %v, want %v; ship HP %g", got, want, s.HP)
		}
	}
	w.combatStep()
	if len(w.Ships) != 0 {
		t.Error("the ship outlived the defenses under 1000 fire")
	}
}

func TestDefensesStopLandings(t *testing.T) {
	for _, tc := range []struct {
		facility FacilityType
		lands    bool
	}{{Defense, false}, {LaserBattery, false}, {OrbitalFortress, false}, {Minefield, true}} {
		w, p := warWorld()
		c := &w.Colonies[0]
		c.removeFacilities(Defense, c.Count(Defense, 0))
		c.addFacilities(tc.facility, 0, 1)
		f := testFleet(w.Home)
		f.Troops = 1e9
		w.Fleets = []Fleet{f}
		w.groundStep()
		if got := c.Owner == p.ID; got != tc.lands {
			t.Errorf("%v: colony taken %v, want %v", tc.facility, got, tc.lands)
		}
	}
}

func TestMinefields(t *testing.T) {
	for _, tc := range []struct {
		mines, fleets int
		wantMines     int
		wantHP        []float64 // of the surviving fleets
	}{
		{0, 1, 0, []float64{500}},
		{1, 1, 0, []float64{250}},
		{2, 1, 0, nil},
		{5, 1, 3, nil},
		{3, 2, 0, []float64{250}},
	} {
		w, p := warWorld()
		c := &w.Colonies[0]
		c.removeFacilities(Defense, c.Count(Defense, 0))
		c.addFacilities(Minefield, 0, tc.mines)
		for range tc.fleets {
			f := testFleet(NoBody)
			f.Target, f.Arrive = w.Home, w.Time
			w.Fleets = append(w.Fleets, f)
		}
		w.combatStep()
		w.combatStep() // a fleet that stays sets off no more
		var hp []float64
		for _, f := range w.Fleets {
			hp = append(hp, f.HP)
		}
		if c.Count(Minefield, 0) != tc.wantMines || !slices.Equal(hp, tc.wantHP) {
			t.Errorf("%d mines, %d fleets: %d mines and fleets %v left, want %d and %v",
				tc.mines, tc.fleets, c.Count(Minefield, 0), hp, tc.wantMines, tc.wantHP)
		}
		if want := mineDamage * float64(tc.mines-tc.wantMines); p.Lost != want {
			t.Errorf("%d mines: they lost %g, want %g", tc.mines, p.Lost, want)
		}
	}
}

func TestJamming(t *testing.T) {
	for _, tc := range []struct {
		suites int
		want   float64 // damage of an hour of 100 fire
	}{{0, 100}, {2, 81}, {6, 53.1441}, {7, 50}, {9, 50}} {
		w, p := warWorld()
		w.Colonies[0].removeFacilities(Defense, w.Colonies[0].Count(Defense, 0))
		cl := ShipClass{Name: "Jammer", Parts: []Part{{CompHull, 4}, {CompFusionReactor, 1}, {CompECM, tc.suites}}}
		w.launch(&w.Colonies[0], &cl, cl.Stats())
		w.Fleets = []Fleet{testFleet(w.Home)}
		w.combatStep()
		if got := w.Ships[0].Stats.HP - w.Ships[0].HP; !near(got, tc.want) || !near(p.Inflicted, tc.want) {
			t.Errorf("%d suites: damage %g, counted as %g, want %g", tc.suites, got, p.Inflicted, tc.want)
		}
	}
}

func TestTroopTraining(t *testing.T) {
	loss := func(id TechID) float64 {
		w, _ := warWorld()
		c := enemyMars(w)
		w.learn(id)
		s := warship(w, legion)
		s.Body = 2
		w.groundStep()
		return c.GarrisonLoss
	}
	// Coilguns raise the technology factor as much as the doctrine does.
	if plain, trained := loss(TechCoilguns), loss(TechMarineCorps); !near(trained, 1.5*plain) {
		t.Errorf("garrison losses %g, with boarding doctrine %g", plain, trained)
	}
}

func TestBombardment(t *testing.T) {
	setup := func() (*World, *Colony, *Ship) {
		w, _ := warWorld()
		c := enemyMars(w)
		s := warship(w, sentinel)
		s.Body = 2
		w.learn(TechKineticBombardment)
		if err := applyNow(w, SetBombard{Ship: s.ID, On: true}); err != nil {
			t.Fatal(err)
		}
		return w, c, s
	}
	w, c, s := setup()
	other, victim := w.polity(1), w.polity(c.Owner)
	other.Relation, victim.Relation = 0, 0
	labor := w.Politics.Factions[Labor].Loyalty
	fire := w.ShipFirepower(s)
	w.groundStep()
	if !near(c.GarrisonLoss, 10*fire) || math.Abs(float64(c.Population())-(1e7-110*fire)) > 2 {
		t.Errorf("firepower %g: garrison lost %g, %d people left", fire, c.GarrisonLoss, c.Population())
	}
	if victim.Relation != -1 || other.Relation != -0.2 || !near(w.Politics.Factions[Labor].Loyalty, labor-0.1) {
		t.Errorf("relations %g and %g, labor's loyalty %g of %g", victim.Relation, other.Relation, w.Politics.Factions[Labor].Loyalty, labor)
	}
	for range 60 {
		w.groundStep()
	}
	if garrison(c) != 0 {
		t.Errorf("garrison %g after 61 days", garrison(c))
	}
	if c.Owner == 0 {
		t.Error("bombardment alone took the colony")
	}

	for name, stop := range map[string]func(w *World, c *Colony, s *Ship){
		"order off":   func(w *World, c *Colony, s *Ship) { s.Bombard = false },
		"peace":       func(w *World, c *Colony, s *Ship) { w.endWar(w.polity(c.Owner)) },
		"our colony":  func(w *World, c *Colony, s *Ship) { c.Owner = 0 },
		"enemy fleet": func(w *World, c *Colony, s *Ship) { w.Fleets = []Fleet{testFleet(2)} },
		"elsewhere":   func(w *World, c *Colony, s *Ship) { s.Body = 1 },
		"forgotten":   func(w *World, c *Colony, s *Ship) { w.forget(TechKineticBombardment) },
	} {
		w, c, s := setup()
		stop(w, c, s)
		pop := c.Population()
		w.groundStep()
		if c.GarrisonLoss != 0 || c.Population() != pop {
			t.Errorf("%s: still bombarded", name)
		}
	}

	w, _ = warWorld()
	s = warship(w, sentinel)
	if applyNow(w, SetBombard{Ship: s.ID, On: true}) == nil {
		t.Error("bombardment without the technology")
	}
}

func TestDistributedCommandBlockade(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	c.Blockaded = true
	before := w.StabilityTarget(c)
	w.learn(TechDistributedCommand)
	if after := w.StabilityTarget(c); !near(after, before+10) {
		t.Errorf("blockaded: stability target %g, then %g", before, after)
	}
}

func TestStandingNavy(t *testing.T) {
	w := solarWorld()
	if applyNow(w, SetPolicy{PolicyNavy, true}) == nil {
		t.Error("standing navy without space warfare doctrine")
	}
	w.learn(TechMilitaryDoctrine)
	s := warship(w, sentinel)
	fire, industry, target := w.ShipFirepower(s), w.Modifier(ModIndustry), w.SatisfactionTarget(MilitaryFaction)
	if err := applyNow(w, SetPolicy{PolicyNavy, true}); err != nil {
		t.Fatal(err)
	}
	if got := w.ShipFirepower(s); !near(got, 1.25*fire) {
		t.Errorf("firepower %g, was %g", got, fire)
	}
	if got := w.Modifier(ModIndustry); !near(got, industry*0.95) {
		t.Errorf("industry %g, was %g", got, industry)
	}
	if got := w.SatisfactionTarget(MilitaryFaction); !near(got, target+10) {
		t.Errorf("the military's target %g, was %g", got, target)
	}
	// In battle too: one hour of fire on a fleet.
	w, _ = warWorld()
	w.Colonies[0].removeFacilities(Defense, w.Colonies[0].Count(Defense, 0))
	w.learn(TechMilitaryDoctrine)
	w.Policies[PolicyNavy] = true
	s = warship(w, sentinel)
	fire = w.ShipFirepower(s)
	w.Fleets = []Fleet{testFleet(w.Home)}
	w.combatStep()
	if got := 500 - w.Fleets[0].HP; !near(got, fire) {
		t.Errorf("dealt %g in an hour, want %g", got, fire)
	}
}

func TestDeterrence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		attack float64 // of our only ship, before bonuses
		policy bool
		want   bool // it deters
	}{
		{"strong fleet", 1000, true, true},
		{"weak fleet", 500, true, false},
		{"no policy", 1000, false, false},
	} {
		wars := func(on bool) int {
			n := 0
			for seed := range uint64(2000) {
				w, p := civWorld(6)
				w.Seed, w.rng = seed, nil
				w.Research.Known[TechDeterrence] = true
				w.Policies[PolicyDeterrence] = on
				w.Ships = []Ship{{ID: 1, Stats: ClassStats{Attack: tc.attack}, Trip: &Trip{}}}
				p.Contact, p.Attitude, p.Relation = Contacted, Hostile, -100
				w.warStep()
				if p.War {
					n++
				}
			}
			return n
		}
		without, with := wars(false), wars(tc.policy)
		if tc.want && (with > without/2 || with == 0) || !tc.want && with != without {
			t.Errorf("%s: %d wars, %d without the policy", tc.name, with, without)
		}
	}
	w, p := civWorld(6)
	w.learn(TechDeterrence)
	before := w.baseRelation(p)
	w.Policies[PolicyDeterrence] = true
	if got := w.baseRelation(p); got != before-5 {
		t.Errorf("relation settles at %g, was %g", got, before)
	}
}

func TestTotalMobilization(t *testing.T) {
	w, _ := warWorld()
	c := &w.Colonies[0]
	on := SetPolicy{PolicyMobilization, true}
	if applyNow(w, on) == nil {
		t.Error("mobilized without the technology")
	}
	w.learn(TechTotalMobilization)
	ships, industry, stability := w.Modifier(ModShipbuilding), w.Modifier(ModIndustry), 0.0
	for _, part := range w.StabilityBreakdown(c) {
		stability += part.Value
	}
	if err := applyNow(w, on); err != nil {
		t.Fatal(err)
	}
	for _, part := range w.StabilityBreakdown(c) {
		stability -= part.Value
	}
	if !near(w.Modifier(ModShipbuilding), ships*2) || !near(w.Modifier(ModIndustry), industry*1.25) || !near(stability, 15) {
		t.Errorf("ship construction %g, industry %g, stability -%g", w.Modifier(ModShipbuilding), w.Modifier(ModIndustry), stability)
	}
	// People get half the goods they want, and that is no shortage.
	c.Stock[ConsumerGoods] = 1e12
	c.GoodsNeed, c.GoodsGot = 0, 0
	w.produce(c)
	if !near(c.GoodsGot, c.GoodsNeed/2) || c.Short[ConsumerGoods] {
		t.Errorf("goods %g of %g, short %v", c.GoodsGot, c.GoodsNeed, c.Short[ConsumerGoods])
	}
	// It ends with the last war, and does not come back with the next.
	rebels := enemyMars(w)
	w.endWar(w.polity(1))
	if !w.policyOn(PolicyMobilization) {
		t.Error("mobilization ended with a war left")
	}
	w.endWar(w.polity(rebels.Owner))
	w.startWar(w.polity(1))
	if w.policyOn(PolicyMobilization) {
		t.Error("mobilization outlived the last war")
	}
	w.endWar(w.polity(1))
	if applyNow(w, on) == nil {
		t.Error("mobilized in peace")
	}
}

func TestMilitaryUpgrades(t *testing.T) {
	for _, tc := range []struct {
		known TechID
		from  ComponentType
		want  ComponentType
	}{
		{TechRailguns, CompInterceptors, CompRailgun},
		{TechRelativisticWeapons, CompCoilgun, CompKillVehicle},
		{TechReactiveArmor, CompArmor, CompReactiveArmor},
		{TechBoronNitrideArmor, CompWhipple, CompBoronNitrideArmor},
	} {
		w := solarWorld()
		w.learn(tc.known)
		if got := w.best(tc.from); got != tc.want {
			t.Errorf("with %s, %s becomes %s", Techs[tc.known].Name, ShipComponents[tc.from].Name, ShipComponents[got].Name)
		}
	}
	w := solarWorld()
	for _, id := range Lines[Military] {
		w.learn(id)
	}
	w.learn(TechFusionReactor)
	if !slices.ContainsFunc(w.SuggestedClasses(), func(c ShipClass) bool { return c.Name == "Sentinel frigate Mk 2" && c.Stats().Attack == 360 }) {
		t.Error("no Sentinel with relativistic kill vehicles suggested")
	}
}

func TestMilitarySaved(t *testing.T) {
	w, _ := warWorld()
	s := warship(w, sentinel)
	s.Bombard = true
	w.Policies[PolicyNavy] = true
	w.Colonies[0].addFacilities(OrbitalFortress, 0, 1)
	w.Colonies[0].FortressDamage = 123
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	c := &got.Colonies[0]
	if !got.Ships[0].Bombard || !got.Policies[PolicyNavy] || c.Count(OrbitalFortress, 0) != 1 || c.FortressDamage != 123 {
		t.Errorf("loaded: bombard %v, policies %v, fortresses %d, damage %g", got.Ships[0].Bombard, got.Policies, c.Count(OrbitalFortress, 0), c.FortressDamage)
	}
}
