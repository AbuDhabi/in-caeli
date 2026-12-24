package sim

import (
	"math"
	"slices"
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
	want := int(math.Ceil(w.ShipBuildDays(c, &s)))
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
	if len(c.ShipQueue) != 0 {
		t.Error("order still queued")
	}
}

func TestShipOrderCommands(t *testing.T) {
	w := testWorld()
	c := &w.Colonies[0]
	yards := slices.Clone(c.Facilities)
	c.Facilities = slices.DeleteFunc(c.Facilities, func(f Facility) bool { return f.Type == Shipyard })
	if w.Apply(AddShipOrder{Colony: 0, Class: 0}) == nil {
		t.Error("order without a shipyard accepted")
	}
	c.Facilities = yards
	if w.Apply(AddShipOrder{Colony: 0, Class: 99}) == nil || w.Apply(AddShipOrder{Colony: 5, Class: 0}) == nil {
		t.Error("bad order accepted")
	}
	w.Apply(AddShipOrder{Colony: 0, Class: 1})
	if err := w.Apply(RemoveShipOrder{Colony: 0, Index: 0}); err != nil || len(w.Colonies[0].ShipQueue) != 0 {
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

func TestServiceNeedsOurs(t *testing.T) {
	for _, tt := range []struct {
		name string
		edit func(c *Colony)
		want bool
	}{
		{"ours", func(c *Colony) { c.Facilities = nil }, true},
		{"blockaded", func(c *Colony) { c.Blockaded = true }, false},
		{"seceded", func(c *Colony) { c.Owner = 1 }, false},
	} {
		w := solarWorld()
		c := &w.Colonies[0]
		w.launch(c, &w.Classes[0], w.Classes[0].Stats())
		s := &w.Ships[0]
		s.Propellant = 0
		tt.edit(c)
		w.supplyShips()
		if got := s.Propellant == s.Stats.Propellant; got != tt.want {
			t.Errorf("%s: refuelled %v, want %v", tt.name, got, tt.want)
		}
	}
}
