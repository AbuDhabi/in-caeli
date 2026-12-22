package sim

import (
	"bytes"
	"testing"
)

// farShip puts a survey ship in orbit of a new body at dist (m) beyond
// Earth, on the same side of the Sun at time 0.
func farShip(w *World, dist float64) *Ship {
	id := BodyID(len(w.Bodies))
	w.Bodies = append(w.Bodies, Body{ID: id, Name: "Far", Kind: KindIceGiant, Parent: 0, Orbit: Orbit{A: AU + dist, GM: SolarGM}})
	w.startSurveys()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Body = id
	return s
}

func TestLightLag(t *testing.T) {
	tests := []struct {
		au    float64
		ticks int // ticks until the order applies
	}{
		{5, 1},  // 2 495 s rounds up to the next tick
		{30, 5}, // 14 962 s: the fifth tick (18 000 s)
	}
	for _, tt := range tests {
		w := solarWorld()
		s := farShip(w, tt.au*AU)
		if want := Time(tt.au * 499); lightTime(tt.au*AU)-want > 1 || want-lightTime(tt.au*AU) > 1 {
			t.Errorf("light time %d s, want about %d", lightTime(tt.au*AU), want)
		}
		if err := w.Apply(MoveShip{Ship: s.ID, Target: 2}); err != nil {
			t.Fatal(err)
		}
		for i := 1; i <= tt.ticks; i++ {
			if len(w.Orders) == 0 {
				t.Fatalf("%g AU: order applied after %d ticks, want %d", tt.au, i-1, tt.ticks)
			}
			w.Tick()
		}
		if len(w.Orders) != 0 {
			t.Errorf("%g AU: order not applied after %d ticks", tt.au, tt.ticks)
		}
	}
}

func TestNoLagAtCapital(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	if err := w.Apply(MoveShip{Ship: w.Ships[0].ID, Target: 2}); err != nil || w.Ships[0].Trip == nil {
		t.Errorf("order at the capital delayed: %v", err)
	}
	if err := w.Apply(AddBuildItem{Colony: 0, Type: Farm, Product: Food}); err != nil || len(w.Colonies[0].Queue) == 0 {
		t.Error("colony order at the capital delayed")
	}
}

func TestRelays(t *testing.T) {
	for _, tt := range []struct {
		shipRelay, capitalRelay, delayed bool
	}{
		{false, false, true}, {true, false, true}, {false, true, true}, {true, true, false},
	} {
		w := solarWorld()
		s := farShip(w, 5*AU)
		s.Stats.Relay = tt.shipRelay
		if tt.capitalRelay {
			w.Colonies[0].addFacilities(RelayStation, 0, 8)
		}
		w.Apply(MoveShip{Ship: s.ID, Target: 2})
		if got := len(w.Orders) > 0; got != tt.delayed {
			t.Errorf("ship relay %v, capital relay %v: delayed %v, want %v", tt.shipRelay, tt.capitalRelay, got, tt.delayed)
		}
		if age := w.ShipReportAge(s); (age > 0) != tt.delayed {
			t.Errorf("report age %d s with relays %v/%v", age, tt.shipRelay, tt.capitalRelay)
		}
	}
}

func TestRelayUnlock(t *testing.T) {
	w := &World{}
	if w.FacilityAvailable(RelayStation) {
		t.Error("relay station before the technology")
	}
	w.learn(TechEntanglementRelay)
	if !w.FacilityAvailable(RelayStation) || !w.ComponentAvailable(CompRelay) {
		t.Error("relay not unlocked")
	}
}

func TestOrderFailsOnArrival(t *testing.T) {
	w := solarWorld()
	s := farShip(w, 5*AU)
	w.Apply(LoadCargo{Ship: s.ID, Resource: Food, Tonnes: 1}) // no colony out there
	w.Tick()
	if len(w.Events) == 0 || w.Events[len(w.Events)-1].Kind != EventOrderFailed {
		t.Error("no failure event")
	}
}

func TestOrdersSaved(t *testing.T) {
	w := solarWorld()
	s := farShip(w, 30*AU)
	w.Apply(MoveShip{Ship: s.ID, Target: 2})
	var b bytes.Buffer
	if err := w.Save(&b); err != nil {
		t.Fatal(err)
	}
	l, err := Load(&b)
	if err != nil {
		t.Fatal(err)
	}
	for range 4 {
		l.Tick()
	}
	if len(l.Orders) != 1 {
		t.Fatal("queued order lost in the save")
	}
	l.Tick()
	if len(l.Orders) != 0 || l.Events[len(l.Events)-1].Kind != EventOrderFailed {
		t.Error("loaded order not delivered") // the trip is too long, so it fails on arrival
	}
}

func TestOrdersInTransit(t *testing.T) {
	w := marsColony(t, Manual)
	c := w.Colonies[1].ID
	for _, cmd := range []Command{
		AddBuildItem{Colony: c, Type: Farm, Product: Food},
		AddShipOrder{Colony: c, Class: 0},
		AddBuildItem{Colony: 0, Type: Farm, Product: Food}, // the capital: no lag
	} {
		if err := w.Apply(cmd); err != nil {
			t.Fatal(err)
		}
	}
	queue, yard := w.OrdersTo(c, false), w.OrdersTo(c, true)
	if len(queue) != 1 || queue[0].Text != "+ "+ItemName(Farm, Food) || queue[0].Arrive <= w.Time {
		t.Errorf("construction orders in transit %+v", queue)
	}
	if len(yard) != 1 || yard[0].Text != "+ "+w.Classes[0].Name {
		t.Errorf("shipyard orders in transit %+v", yard)
	}
	w.Tick()
	if n := len(w.OrdersTo(c, false)) + len(w.OrdersTo(c, true)); n != 0 {
		t.Errorf("%d orders still in transit after they arrived", n)
	}
}

// TestRelayRetransmit checks that a player relay nearer the target than
// the capital shortens an order's light lag, also when it gets near
// while the order is on its way.
func TestRelayRetransmit(t *testing.T) {
	for _, tt := range []struct {
		name         string
		capitalRelay bool
		relay        float64 // m beyond Earth of the relay ship, 0 for none
		late         bool    // the relay ship gets its relay after one tick
		ticks        int     // ticks until the order applies
	}{
		{"no relay", true, 0, false, 5},
		{"no capital relay", false, 25 * AU, false, 5},
		{"relay 5 AU away", true, 25 * AU, false, 1},
		{"relay arrives on the way", true, 25 * AU, true, 3},
	} {
		w := solarWorld()
		if tt.capitalRelay {
			w.Colonies[0].addFacilities(RelayStation, 0, 8)
		}
		relay := -1
		if tt.relay > 0 {
			farShip(w, tt.relay)
			relay = len(w.Ships) - 1
			w.Ships[relay].Stats.Relay = !tt.late
		}
		s := farShip(w, 30*AU)
		s.Stats.Relay = false
		id := s.ID
		if err := w.Apply(MoveShip{Ship: id, Target: 2}); err != nil {
			t.Fatal(err)
		}
		for i := 1; i <= tt.ticks; i++ {
			if len(w.Orders) == 0 {
				t.Fatalf("%s: order applied after %d ticks, want %d", tt.name, i-1, tt.ticks)
			}
			w.Tick()
			if tt.late {
				w.Ships[relay].Stats.Relay = true
			}
		}
		if len(w.Orders) != 0 {
			t.Errorf("%s: order not applied after %d ticks", tt.name, tt.ticks)
		}
	}
}

func TestRelayReportAge(t *testing.T) {
	w := solarWorld()
	w.Colonies[0].addFacilities(RelayStation, 0, 8)
	farShip(w, 25*AU).Stats.Relay = true
	s := farShip(w, 30*AU)
	s.Stats.Relay = false
	if got, want := w.ShipReportAge(s), lightTime(5*AU); got-want > 1 || want-got > 1 {
		t.Errorf("report age %d s, want about %d (light time from the relay)", got, want)
	}
}

// Ship relays and compact relays reach RelayRange; relay stations reach any
// distance. Relays out of reach of each other connect through ones between.
func TestRelayRange(t *testing.T) {
	w := twoSystems()
	w.Systems[1].X = 40 // ly, beyond RelayRange
	w.Systems = append(w.Systems, System{ID: 2, Name: "Mid", X: 20, Star: w.Systems[0].Star})
	w.EnsureSystem(1)
	w.EnsureSystem(2)
	far, mid := w.Systems[1].FirstBody+1, w.Systems[2].FirstBody+1
	w.Colonies[0].addFacilities(RelayStation, 0, 8)

	s := scout(w)
	s.Body = far
	if w.ShipReportAge(s) == 0 {
		t.Error("ship relay 40 ly out is in contact")
	}
	link := scout(w)
	link.Body = mid
	if w.ShipReportAge(s) != 0 || w.ShipReportAge(link) != 0 {
		t.Error("relay chain through a ship 20 ly out not in contact")
	}
	link.Body = far // both far out: neither reaches home
	if w.ShipReportAge(s) == 0 {
		t.Error("two far ship relays in contact without a link")
	}

	w.Colonies = append(w.Colonies, Colony{ID: 1, Body: far, Name: "Far b"})
	col := &w.Colonies[1]
	col.addFacilities(CompactRelay, 0, 1)
	age := func() Time { return w.ReportAge(w.bodyPlace(far, w.Time), relayLink{reach: w.relayReach(col)}) }
	if age() == 0 {
		t.Error("compact relay 40 ly out is in contact")
	}
	col.addFacilities(RelayStation, 0, 1)
	if age() != 0 || w.ShipReportAge(s) != 0 {
		t.Error("relay station 40 ly out, or a ship relay beside it, not in contact")
	}
}
