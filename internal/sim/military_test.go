package sim

import (
	"bytes"
	"compress/gzip"
	"io"
	"math"
	"slices"
	"strings"
	"testing"
)

// testFleet is a fresh alien fleet at body b.
func testFleet(b BodyID) Fleet {
	st := ClassStats{Attack: 100, HP: 500, Intercept: 20, Jamming: 0.1}
	st.Weapons[0], st.Weapons[CompCoilgun-CompInterceptors] = 5, 2
	return Fleet{Polity: 1, Name: "test fleet", Stats: st, HP: st.HP, Body: b, Target: NoBody}
}

// enemyMars adds a colony of 10 million on Mars that has seceded and is at
// war with the player, and returns it.
func enemyMars(w *World) *Colony {
	w.Colonies = append(w.Colonies, Colony{ID: ColonyID(len(w.Colonies)), Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e7}}})
	c := &w.Colonies[len(w.Colonies)-1]
	w.secede(c)
	w.startWar(w.polity(c.Owner))
	return c
}

// TestMilitaryNotNameOnly checks that every Military technology unlocks
// something that exists in the game.
func TestMilitaryNotNameOnly(t *testing.T) {
	// Actions whose rules the tests below cover.
	actions := []string{"trained landing troops", "distributed command", "heavier orbital bombardment", "orbital minefields", "orbital fortresses"}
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
}

func TestLaserAndGarrison(t *testing.T) {
	for _, tc := range []struct {
		name            string
		decadence       float64
		techs           []TechID
		laser, garrison float64 // against 500 firepower and 0.2% of the people
	}{
		{"at its best", 0, nil, 1, 1},
		{"decadent", 1, nil, 0.5, 0.5},
		{"orbital fortresses", 0, []TechID{TechOrbitalFortresses}, 3, 1},
	} {
		w := solarWorld()
		c := &w.Colonies[0]
		only(c, DefenseLaser, Fortifications)
		c.Decadence = tc.decadence
		for _, id := range tc.techs {
			w.Research.Known[id] = true
		}
		if got, want := w.laserFire(c), 500*tc.laser; !near(got, want) {
			t.Errorf("%s: firepower %g, want %g", tc.name, got, want)
		}
		if got, want := w.Garrison(c), 0.002*float64(c.Population())*tc.garrison; !near(got, want) {
			t.Errorf("%s: garrison %g, want %g", tc.name, got, want)
		}
	}
}

// TestDefenseLaser checks that it takes the fire before the ships, falls
// silent at 0 hit points without being lost, and recovers in peace only.
func TestDefenseLaser(t *testing.T) {
	w, _ := warWorld()
	c := &w.Colonies[0]
	only(c, DefenseLaser)
	s := warship(w, sentinel)
	f := testFleet(w.Home)
	f.Stats.Attack, f.Stats.HP, f.HP = 1000, 1e12, 1e12
	f.Stats.Weapons[0], f.Stats.Weapons[CompCoilgun-CompInterceptors] = 50, 20
	w.Fleets = []Fleet{f}
	hours := 0
	for ; w.laserFire(c) > 0 && hours < 50; hours++ {
		if s.HP != s.Stats.HP {
			t.Fatal("the ship was hit before the laser fell silent")
		}
		w.combatStep()
	}
	if hours < 5 || hours == 50 || !c.Has(DefenseLaser) {
		t.Fatalf("5 000 hit points lasted %d hours of 1000 fire", hours)
	}
	for range 5 {
		w.combatStep()
	}
	if len(w.Ships) != 0 {
		t.Error("the ship outlived the laser under 1000 fire")
	}
	w.groundStep()
	if _, left := w.LaserHP(c); left != 0 {
		t.Errorf("%g hit points back under fire", left)
	}
	w.Fleets = nil
	w.groundStep()
	if _, left := w.LaserHP(c); !near(left, 500) || w.laserFire(c) == 0 {
		t.Errorf("%g hit points after a day of peace, want 500", left)
	}
}

func TestDefensesStopLandings(t *testing.T) {
	for _, tc := range []struct {
		facility FacilityType
		lands    bool
	}{{DefenseLaser, false}, {Fortifications, true}} {
		w, p := warWorld()
		c := &w.Colonies[0]
		only(c, tc.facility)
		f := testFleet(w.Home)
		f.Marines = 1e9
		w.Fleets = []Fleet{f}
		w.groundStep()
		if got := c.Owner == p.ID; got != tc.lands {
			t.Errorf("%v: colony taken %v, want %v", tc.facility, got, tc.lands)
		}
	}
}

func TestMinefields(t *testing.T) {
	for _, tc := range []struct {
		known, fortified bool
		hp               float64 // of the fleet
		want             float64 // left after it arrived
	}{
		{true, true, 500, 250},
		{true, true, 200, 0},
		{false, true, 500, 500},
		{true, false, 500, 500},
	} {
		w, p := warWorld()
		only(&w.Colonies[0])
		w.Colonies[0].Facilities[Fortifications] = tc.fortified
		w.Research.Known[TechMinefields] = tc.known
		f := testFleet(NoBody)
		f.HP, f.Target, f.Arrive = tc.hp, w.Home, w.Time
		w.Fleets = []Fleet{f}
		w.combatStep()
		w.combatStep() // a fleet that stays is hit no more
		left := 0.0
		for _, f := range w.Fleets {
			left += f.HP
		}
		if left != tc.want || p.Lost != tc.hp-tc.want {
			t.Errorf("known %v, fortified %v: %g of %g left, %g counted as lost", tc.known, tc.fortified, left, tc.hp, p.Lost)
		}
	}
}

func TestDefenses(t *testing.T) {
	for _, tc := range []struct {
		shields, suites int
		jam, stop       float64
	}{{0, 0, 0, 0}, {0, 2, 0.19, 0}, {0, 6, 0.468559, 0}, {0, 9, 0.5, 0}, {4, 1, 0.1, 20}} {
		w, _ := warWorld()
		cl := ShipClass{Name: "Shield", Parts: []Part{{CompHull, 4}, {CompReactor, 5}, {CompWhipple, tc.shields}, {CompECM, tc.suites}}}
		w.launch(&w.Colonies[0], &cl, cl.Stats())
		ships := []*Ship{&w.Ships[0]}
		if jam, stop := w.jamming(ships), w.interception(ships); math.Abs(jam-tc.jam) > 1e-9 || stop != tc.stop {
			t.Errorf("%d shields, %d suites: jam %g, stop %g points", tc.shields, tc.suites, jam, stop)
		}
	}
}

func TestTroopTraining(t *testing.T) {
	loss := func(id TechID) float64 {
		w, _ := warWorld()
		c := enemyMars(w)
		w.learn(id)
		s := warship(w, legion)
		s.Body, s.Marines = 2, 2000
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
		if err := applyNow(w, SetBombard{Ship: s.ID, Mode: BombardAll}); err != nil {
			t.Fatal(err)
		}
		return w, c, s
	}
	w, c, s := setup()
	other, victim := w.polity(1), w.polity(c.Owner)
	other.Relation, victim.Relation = 0, 0
	fire := 2 * w.ShipFirepower(s) // with tungsten rods
	c.Decadence = 1
	w.groundStep()
	if c.Decadence >= 1 {
		t.Error("decadence did not fall")
	}
	if !near(c.GarrisonLoss, 10*fire) || math.Abs(float64(c.Population())-(1e7-110*fire)) > 2 {
		t.Errorf("firepower %g: garrison lost %g, %d people left", fire, c.GarrisonLoss, c.Population())
	}
	if victim.Relation != -1 || other.Relation != -0.2 {
		t.Errorf("relations %g and %g", victim.Relation, other.Relation)
	}
	for range 60 {
		w.groundStep()
	}
	if w.garrison(c) != 0 {
		t.Errorf("garrison %g after 61 days", w.garrison(c))
	}
	if c.Owner == 0 {
		t.Error("bombardment alone took the colony")
	}

	for name, stop := range map[string]func(w *World, c *Colony, s *Ship){
		"order off":   func(w *World, c *Colony, s *Ship) { s.Bombs = BombardNothing },
		"peace":       func(w *World, c *Colony, s *Ship) { w.endWar(w.polity(c.Owner)) },
		"our colony":  func(w *World, c *Colony, s *Ship) { c.Owner = 0 },
		"enemy fleet": func(w *World, c *Colony, s *Ship) { w.Fleets = []Fleet{testFleet(2)} },
		"elsewhere":   func(w *World, c *Colony, s *Ship) { s.Body = 1 },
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
	if err := applyNow(w, SetBombard{Ship: s.ID}); err != nil {
		t.Errorf("an armed ship cannot bombard: %v", err)
	}
	if err := applyNow(w, SetBombard{Ship: warship(w, legion).ID, Mode: BombardAll}); err == nil {
		t.Error("an unarmed ship bombards")
	}
}

// Ships that go for military targets (human: by default) spare the militia, do
// little harm to all else and stop when none are left.
func TestBombardMilitary(t *testing.T) {
	w, _ := warWorld()
	c := enemyMars(w)
	s := warship(w, sentinel)
	s.Body = 2
	only(c, Fortifications, Munitions, Shipyard)
	c.Marines = 5000
	other, victim := w.polity(1), w.polity(c.Owner)
	other.Relation, victim.Relation = 0, 0
	people, militia, fire := c.Population(), w.militia(c), w.ShipFirepower(s)
	loss := bombardSoldiers * fire / w.fort(c) / marineStrength
	if w.Bombarding(s) != c {
		t.Fatal("not bombarding")
	}
	w.groundStep()
	if c.GarrisonLoss != 0 || math.Abs(c.Marines-(5000-loss)) > 1 || math.Abs(float64(people-c.Population())-10*fire) > 2 {
		t.Errorf("militia lost %g, %g marines of 5000 left, %d people died", c.GarrisonLoss, c.Marines, people-c.Population())
	}
	if !near(victim.Relation, -0.1) || !near(other.Relation, -0.02) {
		t.Errorf("relations %g and %g", victim.Relation, other.Relation)
	}
	s.Stats.Attack = 1e5
	for range 200 {
		w.groundStep()
	}
	if c.Marines != 0 || c.Has(Fortifications) || c.Has(Munitions) || w.Bombarding(s) != nil {
		t.Errorf("still there: %g marines, facilities %v", c.Marines, c.Facilities)
	}
	if e := w.Events[len(w.Events)-1]; !strings.Contains(e.Text, "No military targets") {
		t.Errorf("last event %q", e.Text)
	}
	people = c.Population()
	if w.groundStep(); c.Population() != people || people == 0 || w.militia(c) < 0.5*militia*float64(people)/1e7 {
		t.Errorf("went on without targets: %d people of %d, militia %g", c.Population(), people, w.militia(c))
	}

	// They go for a smaller colony there that has targets; others raze the larger one.
	w.Colonies = append(w.Colonies, Colony{ID: ColonyID(len(w.Colonies)), Name: "Base", Body: 2, Type: StandardHabitat, Owner: w.Colonies[1].Owner, Pops: []Pop{{Size: 1000}}, Marines: 1000})
	c, base := &w.Colonies[len(w.Colonies)-2], &w.Colonies[len(w.Colonies)-1]
	base.Owner = c.Owner
	if w.Bombarding(s) != base {
		t.Error("ignores the other colony")
	}
	if s.Bombs = BombardAll; w.Bombarding(s) != c {
		t.Error("does not raze the larger one")
	}

	// Machines that hold a world are soldiers, and do not build themselves anew.
	w, _ = warWorld()
	c = enemyMars(w)
	s = warship(w, sentinel)
	s.Body = 2
	c.Pops, c.Machines = nil, 1000
	for range 20 {
		w.groundStep()
	}
	if c.Machines != 0 || w.Bombarding(s) != nil {
		t.Errorf("%g machines left", c.Machines)
	}
}

// Soldiers aboard land by themselves, or only when told to (human).
func TestTroopDrop(t *testing.T) {
	setup := func() (*World, *Colony, *Ship) {
		w, _ := warWorld()
		c := enemyMars(w)
		s := warship(w, legion)
		s.Body, s.Marines = 2, 2000
		return w, c, s
	}
	w, c, s := setup()
	if w.groundStep(); s.Marines == 2000 {
		t.Error("did not land by themselves")
	}
	w, c, s = setup()
	apply := func(cmd Command) {
		t.Helper()
		if err := applyNow(w, cmd); err != nil {
			t.Fatal(err)
		}
	}
	apply(SetTroopDrop{Ship: s.ID, Hold: true})
	if w.groundStep(); s.Marines != 2000 || c.GarrisonLoss != 0 {
		t.Error("landed without an order")
	}
	apply(DropTroops{Ship: s.ID})
	if w.groundStep(); s.Marines == 2000 || c.GarrisonLoss == 0 {
		t.Error("did not land on order")
	}
	left := s.Marines
	apply(SetTroopDrop{Ship: s.ID, Hold: true})
	if w.groundStep(); s.Marines != left {
		t.Error("fought on after they were called back")
	}
	apply(DropTroops{Ship: s.ID})
	w.Fleets = []Fleet{testFleet(2)}
	if _, stop := w.DropSite(2); stop == "" {
		t.Error("nothing stops them")
	}
	if w.groundStep(); s.Marines != left || !s.Drop {
		t.Error("landed past a fleet, or forgot the order")
	}
	w.Fleets = nil
	w.endWar(w.polity(c.Owner))
	if w.groundStep(); s.Drop || applyNow(w, DropTroops{Ship: s.ID}) == nil {
		t.Error("an order to attack in peace")
	}

	// As an order for the arrival.
	w, c, s = setup()
	s.Body, s.HoldTroops, s.Propellant = 1, true, s.Stats.Propellant
	apply(MoveShip{Ship: s.ID, Target: 2})
	if !slices.Contains(w.ArrivalTasks(s), Task{Kind: TaskDrop}) {
		t.Fatalf("not offered: %v", w.ArrivalTasks(s))
	}
	apply(OnArrival{Ship: s.ID, Task: Task{Kind: TaskDrop}})
	s.Body, s.Trip = 2, nil
	if w.doArrived(); !s.Drop {
		t.Error("no attack on arrival")
	}
	s.HoldTroops = false
	if work, err := w.ArrivalWork(s, Task{Kind: TaskDrop}); work || err != nil {
		t.Errorf("troops that land by themselves: %v, %v", work, err)
	}
}

// Saves from when a ship bombarded everything or nothing keep the order.
func TestOldBombardOrders(t *testing.T) {
	w, _ := warWorld()
	warship(w, sentinel)
	warship(w, sentinel).Task.Kind = TaskBombard
	warship(w, sentinel)
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	var old bytes.Buffer
	zw := gzip.NewWriter(&old)
	zw.Write(bytes.Replace(data, []byte(`"Bombs":0`), []byte(`"Bombard":true`), 1))
	zw.Close()
	got, err := Load(&old)
	if err != nil {
		t.Fatal(err)
	}
	if s := got.Ships; s[0].Bombs != BombardAll || s[1].Bombs != BombardAll || s[1].Task.Kind != TaskNone || s[2].Bombs != BombardMilitary {
		t.Errorf("modes %v, %v, %v, task %v", s[0].Bombs, s[1].Bombs, s[2].Bombs, s[1].Task)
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
	w.forget(TechMilitaryDoctrine)
	if applyNow(w, SetPolicy{PolicyNavy, true}) == nil {
		t.Error("standing navy without space warfare doctrine")
	}
	w.learn(TechMilitaryDoctrine)
	s := warship(w, sentinel)
	fire, industry := w.ShipFirepower(s), w.Modifier(ModIndustry)
	if err := applyNow(w, SetPolicy{PolicyNavy, true}); err != nil {
		t.Fatal(err)
	}
	if got := w.ShipFirepower(s); !near(got, 1.25*fire) {
		t.Errorf("firepower %g, was %g", got, fire)
	}
	if got := w.Modifier(ModIndustry); !near(got, industry*0.95) {
		t.Errorf("industry %g, was %g", got, industry)
	}
	// In battle too.
	guns := w.fireShip(s, 0, w.navyFactor())
	if len(guns) != 1 || !near(guns[0].power, 12.5) {
		t.Errorf("interceptors fire %+v, want 12.5 points each", guns)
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
	ships, industry := w.Modifier(ModShipbuilding), w.Modifier(ModIndustry)
	if err := applyNow(w, on); err != nil {
		t.Fatal(err)
	}
	stability := 0.0
	for _, part := range w.StabilityBreakdown(c) {
		if part.Name == "total mobilization" {
			stability = part.Value
		}
	}
	if !near(w.Modifier(ModShipbuilding), ships*2) || !near(w.Modifier(ModIndustry), industry*1.25) || stability != -15 {
		t.Errorf("ship construction %g, industry %g, stability %g", w.Modifier(ModShipbuilding), w.Modifier(ModIndustry), stability)
	}
	if got := w.output(c, JobIndulgences); !near(got, warIndulgences*w.InfrastructureGain(c)) {
		t.Errorf("indulgences work at %g", got)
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
		{TechBoronNitrideArmor, CompArmor, CompBoronNitrideArmor},
		{TechPlasmaMagnetospheres, CompWhipple, CompMagneticShield},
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
	s.Bombs, s.HoldTroops = BombardAll, true
	w.Policies[PolicyNavy] = true
	only(&w.Colonies[0], DefenseLaser)
	w.Colonies[0].LaserDamage = 123
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	c := &got.Colonies[0]
	if got.Ships[0].Bombs != BombardAll || !got.Ships[0].HoldTroops || !got.Policies[PolicyNavy] || !c.Has(DefenseLaser) || c.LaserDamage != 123 {
		t.Errorf("loaded: bombard %v, policies %v, laser %v, damage %g", got.Ships[0].Bombs, got.Policies, c.Has(DefenseLaser), c.LaserDamage)
	}
}
