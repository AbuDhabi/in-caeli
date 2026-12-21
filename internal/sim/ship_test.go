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
	days := 0
	for len(w.Ships) == 0 && days < 2000 {
		for range 24 {
			w.Tick()
		}
		days++
	}
	// One shipyard, power and staff permitting: one shipyard-day a day.
	if want := int(s.Work + 0.999); days != want {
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

func TestShipWaitsForGoods(t *testing.T) {
	w, c := bareColony(1e8, Facility{Type: Shipyard, Count: 1}, Facility{Type: NuclearPlant, Count: 1})
	w.Classes = StartingClasses()
	w.Apply(AddShipOrder{Colony: 0, Class: 0})
	day := func() {
		for range 24 {
			w.Tick()
		}
	}
	for range 30 {
		day()
	}
	if len(w.Ships) != 0 || c.ShipQueue[0].Paid {
		t.Fatal("ship built without goods")
	}
	cost := w.Classes[0].Stats().Cost
	for r, t := range cost {
		c.Stock.Add(Resource(r), t)
	}
	c.Stock.Add(Alloys, 1000)
	c.Stock.Add(ConsumerGoods, 1e7) // the people use goods too
	for range int(math.Ceil(w.Classes[0].Stats().Work)) + 1 {
		day()
	}
	if len(w.Ships) != 1 {
		t.Fatal("ship not built after goods arrived")
	}
	if !near(c.Stock[Alloys], 1000) {
		t.Errorf("alloys left %g, want 1000", c.Stock[Alloys])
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

	// Back home at the spaceport: refuelled and resupplied.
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

func TestNoSpaceportNoService(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	i, _ := c.findFacility(Spaceport, 0)
	c.Facilities = slices.Delete(c.Facilities, i, i+1)
	w.launch(c, &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Propellant = 0
	for range 24 {
		w.Tick()
	}
	if s.Propellant != 0 {
		t.Error("refuelled without a spaceport")
	}
}

func TestShipyardsInParallel(t *testing.T) {
	w, c := bareColony(1e8, Facility{Type: Shipyard, Count: 2}, Facility{Type: NuclearPlant, Count: 1})
	w.Classes = StartingClasses()
	w.Apply(AddShipOrder{Colony: 0, Class: 0})
	w.Apply(AddShipOrder{Colony: 0, Class: 0})
	for r, t := range w.Classes[0].Stats().Cost {
		c.Stock.Add(Resource(r), 2*t)
	}
	c.Stock.Add(ConsumerGoods, 1e6) // the people use goods too, 1000 t a day
	// Each shipyard builds one ship: both launch after the class's work.
	for range int(math.Ceil(w.Classes[0].Stats().Work)) + 1 {
		for range 24 {
			w.Tick()
		}
	}
	if len(w.Ships) != 2 || len(c.ShipQueue) != 0 {
		t.Errorf("%d ships, %d still queued; want 2 and 0", len(w.Ships), len(c.ShipQueue))
	}
}
