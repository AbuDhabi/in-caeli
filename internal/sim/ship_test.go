package sim

import (
	"math"
	"testing"
)

// shipyardWorld returns the test world, whose home colony starts with one
// shipyard.
func shipyardWorld() *World { return testWorld() }

func TestShipBuilt(t *testing.T) {
	w := shipyardWorld()
	c := &w.Colonies[0]
	if err := w.Apply(AddShipOrder{Colony: 0, Class: 0}); err != nil {
		t.Fatal(err)
	}
	s := w.Classes[0].Stats()
	want := int(math.Ceil(w.OrbitalDays(s.Points, w.IndustryPoints(c))))
	days := 0
	for len(w.Ships) == 0 && days < 2000 {
		for range 24 {
			w.Tick()
		}
		days++
	}
	if days != want {
		t.Errorf("built after %d days, want %d", days, want)
	}
	sh := w.Ship(1)
	if sh == nil || sh.Body != w.Home || sh.Crew != s.Crew || sh.Propellant != s.Propellant || sh.Supplies != s.Supplies {
		t.Fatalf("ship %+v", sh)
	}
	if len(c.Queue) != 0 && c.Queue[0].Ship {
		t.Error("order still queued")
	}
}

func TestShipOrderCommands(t *testing.T) {
	w := testWorld()
	c := &w.Colonies[0]
	c.Facilities[Shipyard] = false
	if w.Apply(AddShipOrder{Colony: 0, Class: 0}) == nil {
		t.Error("order without a shipyard accepted")
	}
	c.Facilities[Shipyard] = true
	if w.Apply(AddShipOrder{Colony: 0, Class: 99}) == nil || w.Apply(AddShipOrder{Colony: 5, Class: 0}) == nil {
		t.Error("bad order accepted")
	}
	w.Apply(AddShipOrder{Colony: 0, Class: 1})
	if err := w.Apply(RemoveBuildItem{Colony: 0, Index: 0}); err != nil || len(c.Queue) != 0 {
		t.Errorf("remove: %v", err)
	}
}

func TestShipLookup(t *testing.T) {
	w := &World{Ships: []Ship{{ID: 2}, {ID: 5}, {ID: 9}}}
	if w.Ship(5) != &w.Ships[1] || w.Ship(3) != nil {
		t.Error("lookup")
	}
}

func TestSupplies(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	w.launch(c, &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	full := s.Supplies
	day := func() {
		for range 24 {
			w.Tick()
		}
	}

	// At Mars (no colony): one crew-day per crew member per day.
	s.Body = 2
	day()
	if want := full - float64(s.Crew); !near(s.Supplies, want) {
		t.Errorf("supplies %g, want %g", s.Supplies, want)
	}

	// Back home: refuelled and resupplied.
	s.Body, s.Propellant = 1, 0
	day()
	if s.Supplies != full || s.Propellant != s.Stats.Propellant {
		t.Errorf("not serviced: supplies %g, propellant %g", s.Supplies, s.Propellant)
	}

	// Out of supplies: the crew dies off and an urgent event fires once.
	s.Body, s.Supplies = 2, 0.5
	crew := s.Crew
	w.Events = nil
	for range 3 {
		day()
	}
	if s.Crew >= crew || s.Supplies != 0 {
		t.Errorf("crew %d of %d, supplies %g", s.Crew, crew, s.Supplies)
	}
	n := 0
	for _, e := range w.Events {
		if e.Kind == EventOutOfSupplies {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d out-of-supplies events, want 1", n)
	}
	for range 200 {
		day()
	}
	if s.Crew != 0 {
		t.Errorf("crew %d after 200 days without supplies", s.Crew)
	}
}

// Any colony of ours feeds the crew; propellant takes a refinery, helium-3 a
// refinery at a giant, repairs a shipyard. None works in a blockade.
func TestService(t *testing.T) {
	for _, tt := range []struct {
		name                           string
		edit                           func(w *World, c *Colony)
		supplies, fuel, helium, repair bool
	}{
		{"bare", func(w *World, c *Colony) { only(c) }, true, false, false, false},
		{"refinery", func(w *World, c *Colony) { only(c, Refinery) }, true, true, false, false},
		{"refinery at a giant", func(w *World, c *Colony) { only(c, Refinery); w.Bodies[c.Body].Kind = KindGasGiant }, true, true, true, false},
		{"shipyard", func(w *World, c *Colony) { only(c, Shipyard) }, true, false, false, true},
		{"blockaded", func(w *World, c *Colony) { c.Blockaded = true }, false, false, false, false},
		{"seceded", func(w *World, c *Colony) { c.Owner = 1 }, false, false, false, false},
	} {
		w := solarWorld()
		c := &w.Colonies[0]
		s := scout(w)
		s.Stats.Scoop = 0
		s.Propellant, s.WarpFuel, s.Supplies, s.HP = 0, 0, 1000, 1
		tt.edit(w, c)
		w.supplyShips()
		if got := s.Supplies == s.Stats.Supplies; got != tt.supplies {
			t.Errorf("%s: resupplied %v", tt.name, got)
		}
		if got := s.Propellant == s.Stats.Propellant; got != tt.fuel {
			t.Errorf("%s: refuelled %v", tt.name, got)
		}
		if got := s.WarpFuel == s.Stats.WarpFuel; got != tt.helium {
			t.Errorf("%s: helium-3 %v", tt.name, got)
		}
		if got := s.HP > 1; got != tt.repair {
			t.Errorf("%s: repaired %v", tt.name, got)
		}
	}
}

func TestConstructionShipRepairs(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	hurt, yard := &w.Ships[0], &w.Ships[1]
	hurt.Body, yard.Body, yard.Stats.Build = 2, 2, 2
	hurt.HP = 0.5 * hurt.Stats.HP
	if w.supplyShips(); !near(hurt.HP, 0.6*hurt.Stats.HP) {
		t.Errorf("%g of %g points", hurt.HP, hurt.Stats.HP)
	}
	yard.Body = 1
	if w.supplyShips(); !near(hurt.HP, 0.6*hurt.Stats.HP) {
		t.Error("repaired from another body")
	}
}

// The store of a troop bay feeds its soldiers for 360 days. The ship reports
// that it is empty, also when the last day uses up exactly what is left.
func TestTroopBayStore(t *testing.T) {
	w := solarWorld()
	cl := fitted(w, Part{CompThermalRocket, 1}, Part{CompTank, 1}, Part{CompAutomation, 1}, Part{CompReactor, 1}, Part{CompTroopBay, 1})
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	s := &w.Ships[0]
	s.Body, s.Marines = 2, 1000
	reports := func() (n int) {
		for _, e := range w.Events {
			if e.Kind == EventOutOfSupplies {
				n++
			}
		}
		return n
	}
	for range 359 {
		w.supplyShips()
	}
	if s.Crew != 0 || s.Marines != 1000 || reports() != 0 {
		t.Fatalf("after 359 days %d crew, %g soldiers, %d reports", s.Crew, s.Marines, reports())
	}
	if w.supplyShips(); s.Marines != 1000 || reports() != 1 {
		t.Errorf("after 360 days %g soldiers, %d reports", s.Marines, reports())
	}
	if w.supplyShips(); s.Marines >= 1000 || reports() != 1 {
		t.Errorf("after 361 days %g soldiers, %d reports", s.Marines, reports())
	}
}

// Soldiers eat, except in cryo bays, and starve like everyone else.
func TestTroopsEat(t *testing.T) {
	for _, tt := range []struct {
		bay  ComponentType
		eats float64
	}{{CompTroopBay, 1000}, {CompCryoTroopBay, 0}} {
		w := solarWorld()
		cl := fitted(w, Part{CompThermalRocket, 1}, Part{CompTank, 1}, Part{CompQuarters, 1}, Part{CompSupplies, 1}, Part{CompReactor, 1}, Part{tt.bay, 1})
		w.launch(&w.Colonies[0], &cl, cl.Stats())
		s := &w.Ships[0]
		s.Body, s.Marines = 2, 1000
		before := s.Supplies
		if w.supplyShips(); before-s.Supplies != tt.eats+float64(s.Crew) {
			t.Errorf("%s: used %g person-days with %d crew", ShipComponents[tt.bay].Name, before-s.Supplies, s.Crew)
		}
		s.Supplies = 0
		if w.supplyShips(); !near(s.Marines, 1000-tt.eats*crewLossPerDay) {
			t.Errorf("%s: %g soldiers left", ShipComponents[tt.bay].Name, s.Marines)
		}
	}
}
