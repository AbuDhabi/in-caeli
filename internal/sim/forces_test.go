package sim

import (
	"bytes"
	"math"
	"slices"
	"testing"
)

func TestMobilize(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	pop, natives, workers, militia := c.Population(), c.Natives, w.Workers(c), w.Militia(c)
	order := func(cmd Command) {
		t.Helper()
		if err := applyNow(w, cmd); err != nil {
			t.Fatal(err)
		}
	}
	after := func(d Time) { // the daily step, some time later
		w.Time += d
		w.train(c)
	}
	army, armyHome := Mobilize{Army: true}, Demobilize{Army: true}

	// Recruits leave their work at once and are soldiers a year later.
	order(army)
	order(army)
	order(Mobilize{})
	if c.Army != 0 || c.Marines != 0 || c.Population() != pop-2001000 || w.Workers(c) >= workers {
		t.Errorf("army %g, marines %g, %d people of %d", c.Army, c.Marines, c.Population(), pop)
	}
	if len(c.Training) != 2 {
		t.Errorf("training %+v", c.Training)
	}
	if !near(militia, 1e-3*float64(pop)) || !near(w.Garrison(c), w.fort(c)*float64(c.Population())/1000) {
		t.Errorf("militia %g, garrison %g: recruits fight", militia, w.Garrison(c))
	}
	if after(Year - Day); c.Army != 0 {
		t.Error("an army before its time")
	}
	if after(Day); c.Army != 2e6 || c.Marines != 0 {
		t.Errorf("after a year: army %g, marines %g", c.Army, c.Marines)
	}
	if after(Year); c.Marines != 1000 || len(c.Training) != 0 {
		t.Errorf("after two years: marines %g, training %+v", c.Marines, c.Training)
	}
	if got, want := w.Garrison(c), w.fort(c)*(float64(c.Population())/1000+5*2001000); !near(got, want) {
		t.Errorf("garrison %g, want %g", got, want)
	}

	// The broken unit goes home first, at once, as reservists, who are the
	// first to be called up and are ready much sooner.
	c.Army, c.ArmyReserve, pop = 1.4e6, 0, c.Population()
	if order(armyHome); c.Army != 1e6 || c.Reservists(true) != 4e5 || c.Population() != pop+4e5 {
		t.Errorf("sent home: army %g, %g reservists", c.Army, c.Reservists(true))
	}
	if order(army); c.Reservists(true) != 0 || c.Population() != pop-6e5 {
		t.Errorf("%g reservists left at home", c.Reservists(true))
	}
	if after(Year / 6); c.Army != 1.4e6 {
		t.Errorf("after two months: army %g", c.Army)
	}
	if after(Year - Year/6); c.Army != 2e6 {
		t.Errorf("after a year: army %g", c.Army)
	}

	// Units with losses fill up first, counting who is in training.
	c.Army, pop = 1.4e6, c.Population()
	order(army)
	if n := c.InTraining(true); n != 6e5 {
		t.Errorf("%g fill up the army", n)
	}
	order(army)
	if n := c.InTraining(true); n != 1.6e6 {
		t.Errorf("%g in training with a new army", n)
	}
	// Recruits are sent home before soldiers, and are no reservists.
	order(armyHome)
	order(armyHome)
	if c.Army != 1e6 || len(c.Training) != 0 || c.Reservists(true) != 4e5 || c.Population() != pop+4e5 {
		t.Errorf("army %g, training %+v, %g reservists, %d people of %d", c.Army, c.Training, c.Reservists(true), c.Population(), pop)
	}
	order(armyHome)
	if c.Army != 0 || c.Natives != natives || applyNow(w, armyHome) == nil {
		t.Errorf("army %g, natives %g", c.Army, c.Natives)
	}
	// Reservists sent home from their training stay reservists.
	order(army)
	order(armyHome)
	if c.Reservists(true) != 1.4e6 {
		t.Errorf("%g reservists after a training broken off", c.Reservists(true))
	}
	for range 365 {
		w.train(c)
	}
	if got := c.Reservists(true) / 1.4e6; math.Abs(got-0.905) > 0.002 {
		t.Errorf("%g of the reservists left after a year", got)
	}

	for name, x := range map[string]func(){
		"too few people": func() { c.Pops[0].Size = 9e6 },
		"small habitat":  func() { c.Type = AsteroidHabitat },
		"not ours":       func() { c.Owner = 1 },
	} {
		w = solarWorld()
		c = &w.Colonies[0]
		if x(); applyNow(w, army) == nil || len(c.Training) != 0 {
			t.Errorf("%s: mobilized an army", name)
		}
	}
	// Recruits count toward the tenth of the people, too.
	w = solarWorld()
	c = &w.Colonies[0]
	c.Pops[0].Size = 1.5e7
	order(army)
	if applyNow(w, army) == nil {
		t.Error("two armies out of 15 million people")
	}
	// A conqueror sends them home.
	w.Polities = []Polity{{ID: 1, Name: "Foe"}}
	c.ArmyReserve = 5
	if w.capture(c, 1); len(c.Training) != 0 || c.Population() != 1.5e7 || c.ArmyReserve != 0 {
		t.Errorf("captured: training %+v, %d people", c.Training, c.Population())
	}
}

// All units train at the same time, and each day's orders keep their dates.
func TestTrainingOrders(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	c.Pops[0].Size = 8e9
	start := w.Time
	mobilize := func(n int) {
		t.Helper()
		for range n {
			if err := applyNow(w, Mobilize{Army: true}); err != nil {
				t.Fatal(err)
			}
		}
	}
	mobilize(30)
	w.Time += 5 * Hour
	mobilize(20) // the same day
	w.Time = start + 10*Day
	mobilize(3)
	want := []Training{{Army: true, People: 5e7, Ordered: start, Ready: start + Year}, {Army: true, People: 3e6, Ordered: start + 10*Day, Ready: start + 10*Day + Year}}
	if !slices.Equal(c.Training, want) {
		t.Errorf("orders %+v, want %+v", c.Training, want)
	}
	w.Time = start + Year
	if w.train(c); c.Army != 5e7 || !slices.Equal(c.Training, want[1:]) {
		t.Errorf("after a year: army %g, orders %+v", c.Army, c.Training)
	}
	// Saves from before orders had a date.
	c.Training[0].Ordered = 0
	var b bytes.Buffer
	if err := w.Save(&b); err != nil {
		t.Fatal(err)
	}
	l, err := Load(&b)
	if err != nil {
		t.Fatal(err)
	}
	if got := l.Colonies[0].Training; !slices.Equal(got, want[1:]) {
		t.Errorf("loaded orders %+v", got)
	}
}

func TestCarryTroops(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	c.Army, c.Marines = 2.5e6, 1500
	small := warship(w, legion).ID
	if applyNow(w, LoadTroops{Ship: small, Unit: UnitArmy}) == nil {
		t.Error("an army fits into 2 troop bays")
	}
	if err := applyNow(w, LoadTroops{Ship: small}); err != nil || w.Ship(small).Marines != 1500 || c.Marines != 0 {
		t.Errorf("%v: %g marines aboard, %g left", err, w.Ship(small).Marines, c.Marines)
	}
	if applyNow(w, LoadTroops{Ship: warship(w, sentinel).ID}) == nil {
		t.Error("soldiers in a ship without troop bays")
	}
	i := w.ClassIndex("Goliath army transport")
	big := warship(w, i).ID
	if err := applyNow(w, LoadTroops{Ship: big, Unit: UnitArmy}); err != nil || w.Ship(big).Army != 1e6 || c.Army != 1.5e6 {
		t.Errorf("%v: army of %g aboard, %g left", err, w.Ship(big).Army, c.Army)
	}
	if applyNow(w, LoadTroops{Ship: big, Unit: UnitArmy}) == nil {
		t.Error("a second army fits")
	}

	// Armies do not fit into small habitats.
	w.addHabitat(StandardHabitat, w.Home, "test")
	if applyNow(w, LandTroops{Ship: big, Colony: 1}) == nil {
		t.Error("an army in a standard habitat")
	}
	if err := applyNow(w, LandTroops{Ship: small, Colony: 1}); err != nil || w.Colonies[1].Marines != 1500 || w.Ship(small).Soldiers() != 0 {
		t.Errorf("%v: %g marines landed", err, w.Colonies[1].Marines)
	}
	if applyNow(w, LandTroops{Ship: small, Colony: 1}) == nil {
		t.Error("landed nobody")
	}
}

// Soldiers eat nothing at a colony, and do not work.
func TestArmyNeedsNothing(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	need, points := w.Met(c, JobLifeSupport), w.IndustryPoints(c)
	c.Army = 1e8
	if w.Met(c, JobLifeSupport) != need || w.IndustryPoints(c) != points {
		t.Error("an army changes the economy")
	}
}

// The troops of one day fight together, armies only where they have room, and
// both kinds of defender fall.
func TestInvade(t *testing.T) {
	w, _ := warWorld()
	c := enemyMars(w) // 10 000 militia
	c.Marines = 1000
	c.Decadence = 0
	force := func(n int, each float64) []troops {
		var ts []troops
		for range n {
			m, a := each, 0.0
			ts = append(ts, troops{&a, &m, 1, 1})
		}
		return ts
	}
	left := func(ts []troops) (n float64) {
		for _, x := range ts {
			n += *x.marines + *x.army
		}
		return n
	}
	one, five := force(1, 5000), force(5, 1000)
	pop := c.Population()
	w.invade(c, one, 1)
	if want := 5000 - 0.1*15000; left(one) != want {
		t.Errorf("%g left of 5000, want %g", left(one), want)
	}
	// 2500 of 15 000 strength fell: a sixth of the militia and of the marines.
	if got := pop - c.Population(); got != 1667 || c.Marines != 833 {
		t.Errorf("%d militia fell, %g marines left", got, c.Marines)
	}
	c.GarrisonLoss, c.Marines, c.Pops[0].Size = 0, 1000, 1e7
	if w.invade(c, five, 1); math.Abs(left(five)-left(one)) > 5 {
		t.Errorf("five ships have %g left, one %g", left(five), left(one))
	}

	c.Type = StandardHabitat
	army, none := 1e6, 0.0
	if strength(c, []troops{{&army, &none, 1, 1}}) != 0 {
		t.Error("an army storms a small habitat")
	}
	if a, m := 0.0, 1.0; strength(c, []troops{{&a, &m, 1, 1}}) != marineSpace {
		t.Error("marines are not at their best in a habitat")
	}
}

// Large interstellar polities send armies now and then, small ones never.
func TestInvasionFleets(t *testing.T) {
	for _, tc := range []struct{ people, army float64 }{{1e9, 0}, {5e9, 2e6}, {1e11, 5e6}} {
		n, fleets := 0, 0
		for seed := range uint64(400) {
			w, p := warWorld()
			w.Seed, w.rng = seed, nil
			f := newFleet(p)
			p.Population, p.Relation, p.Reserve = int64(tc.people), -100, f.Attack()
			w.warStep()
			for _, f := range w.Fleets {
				if fleets++; f.Army > 0 {
					n++
					if f.Army != tc.army {
						t.Fatalf("%g people send %g soldiers", tc.people, f.Army)
					}
				}
			}
		}
		if share := float64(n) / float64(fleets); tc.army == 0 && n > 0 || tc.army > 0 && math.Abs(share-invasionShare) > 0.07 {
			t.Errorf("%g people: %d of %d fleets bring armies", tc.people, n, fleets)
		}
	}
}
