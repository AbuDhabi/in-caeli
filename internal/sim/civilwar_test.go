package sim

import (
	"math"
	"testing"
)

func TestCivilWarChance(t *testing.T) {
	for _, tt := range []struct {
		name                 string
		stability, decadence float64
		change               func(w *World, home, mars *Colony)
		want                 float64 // a year
	}{
		{"placid and driven", 80, 0, nil, 0},
		{"placid and decadent", 80, 1, nil, 0.003},
		{"riots", 25, 0, nil, 0.025},
		{"anarchy", 0, 1, nil, 0.103},
		{"another civil war", 25, 0, func(w *World, home, mars *Colony) { home.CivilWar = &CivilWar{} }, 0.05},
		{"another, but calm", 80, 0, func(w *World, home, mars *Colony) { home.CivilWar = &CivilWar{} }, 0},
		{"high unrest", 25, 0, func(w *World, home, mars *Colony) { w.Unrest = 2 }, 0.0375},
		{"one already", 0, 1, func(w *World, home, mars *Colony) { mars.CivilWar = &CivilWar{} }, 0},
		{"machine uprising", 0, 1, func(w *World, home, mars *Colony) { mars.Uprising = &Uprising{} }, 0},
		{"soon after the last", 0, 1, func(w *World, home, mars *Colony) { mars.NextCivilWar = w.Time + 1 }, 0},
		{"few people", 0, 1, func(w *World, home, mars *Colony) { mars.Pops[0].Size = 9999 }, 0},
		{"no contact", 0, 1, func(w *World, home, mars *Colony) { mars.Silent = &Silence[Colony]{} }, 0},
	} {
		w, home, mars := societyWorld()
		mars.Stability, mars.Decadence = tt.stability, tt.decadence
		if tt.change != nil {
			tt.change(w, home, mars)
		}
		if got := w.civilWarChance(mars); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("%s: %g a year, want %g", tt.name, got, tt.want)
		}
	}
}

// The rebels are the stronger, the more decadent and the less stable the
// world, and are of a faction that is not in power.
func TestCivilWarBegins(t *testing.T) {
	for _, tt := range []struct{ stability, decadence, first float64 }{{30, 0, 0.18}, {10, 0.5, 0.435}, {0, 1, 0.65}} {
		seen := 0
		for seed := range uint64(20) {
			w, home, mars := societyWorld()
			w.Seed, w.rng = seed, nil
			home.Stability, home.Decadence = 80, 0
			mars.Stability, mars.Decadence = tt.stability, tt.decadence
			for i := 0; i < 5000 && mars.CivilWar == nil; i++ {
				w.civilWarRisk()
			}
			cw := mars.CivilWar
			if cw == nil {
				continue
			}
			seen++
			if cw.Held < 0.75*tt.first-1e-9 || cw.Held > min(0.8, 1.25*tt.first)+1e-9 || cw.Faction == mars.Faction || home.CivilWar != nil {
				t.Errorf("stability %g, decadence %g: %+v", tt.stability, tt.decadence, *cw)
			}
		}
		if seen == 0 {
			t.Errorf("stability %g, decadence %g: no civil war", tt.stability, tt.decadence)
		}
	}
}

// Only whole units that were trained on the world join the rebels, in
// proportion and rounded for the government (human).
func TestWhoJoinsRebels(t *testing.T) {
	w, _, mars := societyWorld()
	mars.Pops[0].Size = 1e9
	mars.force(UnitArmy).add([]Origin{{mars.ID, 5e6}, {0, 3e6}})
	mars.force(UnitMarines).add([]Origin{{0, 4000}})
	militia := w.Militia(mars)
	w.startCivilWar(mars, Moralists, 0.5)
	cw := mars.CivilWar
	if cw.Army != 2e6 || cw.Marines != 0 || mars.Army != 6e6 || mars.Marines != 4000 {
		t.Errorf("rebels: army %g, marines %g; ours %g and %g", cw.Army, cw.Marines, mars.Army, mars.Marines)
	}
	if !near(mars.Offworld(UnitArmy), 0.5) || mars.Offworld(UnitMarines) != 1 {
		t.Errorf("off-world shares %g and %g", mars.Offworld(UnitArmy), mars.Offworld(UnitMarines))
	}
	if !near(w.Militia(mars), militia/2) || !near(w.rebelMilitia(mars)/w.fort(mars), militia/2) {
		t.Errorf("militia of %g split into %g and %g", militia, w.Militia(mars), w.rebelMilitia(mars)/w.fort(mars))
	}
	if g, r := w.GroundDefense(mars), w.RebelStrength(mars); !near(g-r, w.PlayerFactor()*w.fort(mars)*5*(4e6+4000)) {
		t.Errorf("strengths %g and %g", g, r)
	}
}

// fightCivilWar runs the civil war at c to its end and returns its days.
func fightCivilWar(t *testing.T, w *World, c *Colony) int {
	t.Helper()
	for d := range 3000 {
		if !w.civilWarStep(c) {
			return d
		}
	}
	t.Fatal("the civil war never ended")
	return 0
}

func TestCivilWarLost(t *testing.T) { // by the rebels
	w, _, mars := societyWorld()
	mars.Pops[0].Size, mars.Decadence = 1e9, 0.9
	mars.force(UnitArmy).add([]Origin{{mars.ID, 4e6}})
	made, food := w.IndustryPoints(mars), w.Met(mars, JobLifeSupport)
	w.startCivilWar(mars, Moralists, 0.25)
	if got := w.IndustryPoints(mars); !near(got, 0.75*made) || w.Met(mars, JobLifeSupport) != food {
		t.Errorf("industry %g of %g, life support %g of %g", got, made, w.Met(mars, JobLifeSupport), food)
	}
	if w.coupChance(mars, mars.NextCoup) != 0 || w.restless(mars) {
		t.Error("coups or demands during a civil war")
	}
	days := fightCivilWar(t, w, mars)
	if days < 30 || days > 400 || mars.Owner != 0 || mars.Faction != Populists || mars.CivilWar != nil {
		t.Errorf("%d days, owner %d, %v in power", days, mars.Owner, mars.Faction)
	}
	if mars.Army <= 2e6 || mars.Army >= 4e6 || mars.Offworld(UnitArmy) != 0 || mars.Population() >= 1e9 || mars.Population() < 9e8 {
		t.Errorf("army %g, %d people", mars.Army, mars.Population())
	}
	if mars.Decadence >= 0.9 || w.civilWarChance(mars) != 0 {
		t.Errorf("decadence %g, chance of the next %g", mars.Decadence, w.civilWarChance(mars))
	}
}

func TestCivilWarWon(t *testing.T) {
	begin := func() (*World, *Colony) {
		w, _, mars := societyWorld()
		mars.Pops[0].Size = 1e9
		w.startCivilWar(mars, Moralists, 0.6)
		return w, mars
	}
	w, mars := begin()
	fightCivilWar(t, w, mars)
	p := w.polity(mars.Owner)
	if p == nil || !p.War || !p.Rebelled || p.Faction != Moralists || mars.Faction != Moralists || mars.CivilWar != nil || w.Lost != nil {
		t.Fatalf("owner %d, polity %+v", mars.Owner, p)
	}
	// Soldiers from elsewhere turn it, stationed there or in orbit.
	w, mars = begin()
	mars.force(UnitArmy).add([]Origin{{0, 1e6}})
	if fightCivilWar(t, w, mars); mars.Owner != 0 {
		t.Error("lost with an army from Earth")
	}
	w, mars = begin()
	s := w.Ship(shipAtMars(w, legion))
	s.Army = 1e6
	if fightCivilWar(t, w, mars); mars.Owner != 0 || s.Army >= 1e6 {
		t.Errorf("owner %d with an army of %g in orbit", mars.Owner, s.Army)
	}
	// Out of contact, the world stays ours until the war is over.
	w, mars = begin()
	mars.Silent = &Silence[Colony]{Since: w.Time - 1}
	if w.secessionStep(); mars.Owner != 0 {
		t.Error("seceded during a civil war")
	}

	// The capital: another world takes its place, or the game is lost.
	w, home, mars := societyWorld()
	w.startCivilWar(home, Moralists, 0.7)
	if fightCivilWar(t, w, home); home.Owner == 0 || w.Capital() != mars {
		t.Errorf("owner %d of the old capital", home.Owner)
	}
	w = solarWorld()
	w.startCivilWar(&w.Colonies[0], Moralists, 0.7)
	fightCivilWar(t, w, &w.Colonies[0])
	if w.checkLoss(); w.Lost == nil {
		t.Error("the only world left, but the game goes on")
	}
}

func TestSwitchSides(t *testing.T) {
	w, home, mars := societyWorld()
	if applyNow(w, SwitchSides{Colony: 1}) == nil {
		t.Error("changed sides without a civil war")
	}
	mars.Pops[0].Size = 1e9
	mars.force(UnitArmy).add([]Origin{{mars.ID, 5e6}, {0, 3e6}})
	home.Loyalty, home.Stability, mars.Loyalty, mars.Stability = 100, 70, 60, 50
	w.startCivilWar(mars, Moralists, 0.6)
	ours, theirs := w.GroundDefense(mars), w.RebelStrength(mars)
	if err := applyNow(w, SwitchSides{Colony: 1}); err != nil {
		t.Fatal(err)
	}
	cw := mars.CivilWar
	if mars.Faction != Moralists || cw.Faction != Populists || !near(cw.Held, 0.4) {
		t.Errorf("%v in power, %+v", mars.Faction, *cw)
	}
	// Three of the five local armies had joined the rebels; those of Earth stay.
	if cw.Army != 2e6 || mars.Army != 6e6 || !near(mars.Offworld(UnitArmy), 0.5) {
		t.Errorf("armies %g and %g, off-world %g", mars.Army, cw.Army, mars.Offworld(UnitArmy))
	}
	off := w.PlayerFactor() * w.fort(mars) * armyStrength * 3e6
	if !near(w.GroundDefense(mars), theirs+off) || !near(w.RebelStrength(mars), ours-off) {
		t.Errorf("strengths %g and %g, were %g and %g", w.GroundDefense(mars), w.RebelStrength(mars), ours, theirs)
	}
	if home.Loyalty != 75 || home.Stability != 65 || mars.Loyalty != 35 || mars.Stability != 45 {
		t.Errorf("home %g and %g, Mars %g and %g", home.Loyalty, home.Stability, mars.Loyalty, mars.Stability)
	}
	if fightCivilWar(t, w, mars); mars.Owner != 0 || mars.Faction != Moralists {
		t.Errorf("owner %d, %v in power", mars.Owner, mars.Faction)
	}
}

// Soldiers remember where they were trained, wherever they go.
func TestOrigins(t *testing.T) {
	w, home, mars := societyWorld()
	home.force(UnitMarines).add([]Origin{{0, 3000}})
	mars.force(UnitMarines).add([]Origin{{1, 1000}})
	s := w.Ship(shipAtMars(w, legion))
	s.Body = home.Body
	order := func(cmd Command) {
		t.Helper()
		if err := applyNow(w, cmd); err != nil {
			t.Fatal(err)
		}
	}
	order(LoadTroops{Ship: s.ID, Colony: 0})
	s.Body = mars.Body
	order(LandTroops{Ship: s.ID, Colony: 1})
	if mars.Marines != 3000 || !near(mars.Offworld(UnitMarines), 2.0/3) || home.Offworld(UnitMarines) != 0 {
		t.Errorf("%g marines on Mars, %g off-world", mars.Marines, mars.Offworld(UnitMarines))
	}
	// Losses take all alike; those trained there leave first.
	mars.Marines = fallen(mars.Marines, 0.1)
	if !near(mars.Offworld(UnitMarines), 2.0/3) {
		t.Errorf("%g off-world after losses", mars.Offworld(UnitMarines))
	}
	order(LoadTroops{Ship: s.ID, Colony: 1})
	if got := s.force(UnitMarines).people(); s.Marines != 2000 || got[0] != (Origin{0, 1100}) || got[1] != (Origin{1, 900}) || mars.Offworld(UnitMarines) != 1 {
		t.Errorf("aboard %v, %g off-world left", got, mars.Offworld(UnitMarines))
	}
	// Back home, those of Mars are the strangers.
	s.Body = home.Body
	order(LandTroops{Ship: s.ID, Colony: 0})
	if home.Marines != 3000 || !near(home.Offworld(UnitMarines), 0.3) {
		t.Errorf("%g marines at home, %g off-world", home.Marines, home.Offworld(UnitMarines))
	}
}
