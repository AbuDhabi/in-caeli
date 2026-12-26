package sim

import (
	"math"
	"testing"
)

func TestMobilize(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	pop, natives := c.Population(), c.Natives
	workers := w.Workers(c)
	militia := w.Militia(c)
	for range 2 {
		if err := applyNow(w, Mobilize{Colony: 0, Army: true}); err != nil {
			t.Fatal(err)
		}
	}
	if err := applyNow(w, Mobilize{Colony: 0}); err != nil {
		t.Fatal(err)
	}
	if c.Army != 2e6 || c.Marines != 1000 || c.Population() != pop-2001000 {
		t.Errorf("army %g, marines %g, %d people of %d", c.Army, c.Marines, c.Population(), pop)
	}
	if !near(militia, 1e-3*float64(pop)) || w.Workers(c) >= workers {
		t.Errorf("militia %g, workers %g then %g", militia, workers, w.Workers(c))
	}
	if got, want := w.Garrison(c), w.fort(c)*(float64(c.Population())/1000+5*2001000); !near(got, want) {
		t.Errorf("garrison %g, want %g", got, want)
	}

	// Units with losses fill up first, and go home first.
	c.Army, pop = 1.4e6, c.Population()
	if applyNow(w, Mobilize{Colony: 0, Army: true}); c.Army != 2e6 || c.Population() != pop-6e5 {
		t.Errorf("filled up to %g", c.Army)
	}
	c.Army, pop = 1.4e6, c.Population()
	if applyNow(w, Demobilize{Colony: 0, Army: true}); c.Army != 1e6 || c.Population() != pop+4e5 {
		t.Errorf("down to %g", c.Army)
	}
	if applyNow(w, Demobilize{Colony: 0, Army: true}); c.Army != 0 || c.Natives != natives {
		t.Errorf("down to %g, natives %g", c.Army, c.Natives)
	}
	if applyNow(w, Demobilize{Colony: 0, Army: true}) == nil {
		t.Error("demobilized an army that is not there")
	}

	for name, x := range map[string]func(){
		"too few people": func() { c.Pops[0].Size = 9e6 },
		"blockaded":      func() { c.Blockaded = true },
		"uprising":       func() { c.Uprising = &Uprising{} },
		"small habitat":  func() { c.Type = AsteroidHabitat },
		"not ours":       func() { c.Owner = 1 },
	} {
		w = solarWorld()
		c = &w.Colonies[0]
		if x(); applyNow(w, Mobilize{Colony: 0, Army: true}) == nil || c.Army != 0 {
			t.Errorf("%s: mobilized an army", name)
		}
	}
}

func TestCarryTroops(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	c.Army, c.Marines = 2.5e6, 1500
	small := warship(w, legion).ID
	if applyNow(w, LoadTroops{Ship: small, Army: true}) == nil {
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
	if err := applyNow(w, LoadTroops{Ship: big, Army: true}); err != nil || w.Ship(big).Army != 1e6 || c.Army != 1.5e6 {
		t.Errorf("%v: army of %g aboard, %g left", err, w.Ship(big).Army, c.Army)
	}
	if applyNow(w, LoadTroops{Ship: big, Army: true}) == nil {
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
			ts = append(ts, troops{&a, &m})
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
	if strength(c, []troops{{&army, &none}}) != 0 {
		t.Error("an army storms a small habitat")
	}
	if a, m := 0.0, 1.0; strength(c, []troops{{&a, &m}}) != marineSpace {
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
			p.Population, p.Relation, p.Reserve = int64(tc.people), -100, fleetSize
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
