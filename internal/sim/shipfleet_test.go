package sim

import (
	"slices"
	"testing"
)

// fleetWorld is solarWorld with a Pathfinder, a Caravel and a Sentinel at home
// in fleet 1.
func fleetWorld() (*World, []ShipID) {
	w := solarWorld()
	for _, cl := range []int{0, caravel, sentinel} {
		warship(w, cl).Fleet = 1
	}
	return w, w.FleetShips(1)
}

func moves(ids []ShipID, to BodyID) FleetOrder {
	o := FleetOrder{Fleet: 1}
	for _, id := range ids {
		o.Orders = append(o.Orders, MoveShip{Ship: id, Target: to})
	}
	return o
}

func TestSetFleet(t *testing.T) {
	w, ids := fleetWorld()
	if n := w.FreeFleet(); n != 2 {
		t.Errorf("free fleet %d, want 2", n)
	}
	if err := applyNow(w, SetFleet{Ships: ids[:1], Fleet: 2}); err != nil || len(w.FleetShips(1)) != 2 || len(w.FleetShips(2)) != 1 {
		t.Errorf("moved to fleet 2: %v, fleets %v and %v", err, w.FleetShips(1), w.FleetShips(2))
	}
	if applyNow(w, SetFleet{Ships: []ShipID{ids[1], 99}}) == nil || len(w.FleetShips(1)) != 2 {
		t.Error("an order with an unknown ship changed the fleet")
	}
	if err := applyNow(w, SetFleet{Ships: ids[1:]}); err != nil || w.FreeFleet() != 1 {
		t.Errorf("disbanded: %v, free fleet %d", err, w.FreeFleet())
	}
}

// A fleet at one place flies as its slowest ship would; one that is spread
// out does not.
func TestFleetPace(t *testing.T) {
	w, ids := fleetWorld()
	var last Time
	var accel, cruise []float64
	for _, id := range ids {
		tr, _, err := w.PlanTrip(w.Ship(id), 2)
		if err != nil {
			t.Fatal(err)
		}
		last = max(last, tr.Arrive)
		accel, cruise = append(accel, tr.Accel), append(cruise, tr.Cruise)
	}
	if slices.Min(accel) == slices.Max(accel) {
		t.Fatal("all ships are equally fast")
	}
	if err := applyNow(w, moves(ids, 2)); err != nil {
		t.Fatal(err)
	}
	trip := func(id ShipID) Trip { // but for where each one started
		tr := *w.Ship(id).Trip
		tr.Start = nil
		return tr
	}
	first := trip(ids[0])
	for _, id := range ids {
		s := w.Ship(id)
		if trip(id) != first || s.Trip.Accel != slices.Min(accel) || s.Trip.Arrive < last {
			t.Errorf("%s flies %+v, want acceleration %g and arrival not before %v", s.Name, *s.Trip, slices.Min(accel), last)
		}
		if s.Propellant <= 0 || s.Propellant >= s.Stats.Propellant {
			t.Errorf("%s has %g kg of propellant left", s.Name, s.Propellant)
		}
	}
	runDays(w, 5)
	if err := applyNow(w, moves(ids, 1)); err != nil {
		t.Fatalf("new course: %v", err)
	}
	if trip(ids[0]) != trip(ids[2]) {
		t.Error("a new course under way split the fleet")
	}

	w, ids = fleetWorld()
	if err := applyNow(w, moves(ids, 2)); err != nil {
		t.Fatal(err)
	}
	runDays(w, 5)
	var cancel []Command
	for _, id := range ids {
		cancel = append(cancel, CancelOrder{Ship: id})
	}
	if err := applyNow(w, FleetOrder{Fleet: 1, Orders: cancel}); err != nil || trip(ids[0]) != trip(ids[2]) || trip(ids[0]).Target != 1 {
		t.Errorf("cancelling split the fleet: %v", err)
	}

	w, ids = fleetWorld()
	w.Ship(ids[0]).Body = 2
	if err := applyNow(w, moves(ids[1:], 2)); err != nil {
		t.Fatal(err)
	}
	if w.Ship(ids[1]).Trip.Accel == w.Ship(ids[2]).Trip.Accel {
		t.Error("ships of a fleet that is spread out fly at the same pace")
	}
}

// If one ship cannot, none does.
func TestFleetOrderRefused(t *testing.T) {
	for name, spoil := range map[string]func(*World, *Ship){
		"no propellant":  func(w *World, s *Ship) { s.Propellant = 0 },
		"no supplies":    func(w *World, s *Ship) { s.Supplies, s.Body = float64(2*s.Eaters()), 2 },
		"out of contact": func(w *World, s *Ship) { s.Silent = &Silence[Ship]{Known: *s} },
	} {
		w, ids := fleetWorld()
		w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Far", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: 1.7 * AU, GM: SolarGM}})
		spoil(w, w.Ship(ids[2]))
		before, events := slices.Clone(w.Ships), len(w.Events)
		if w.Apply(moves(ids, 3)) == nil {
			t.Errorf("%s: not refused", name)
		}
		for i := range before {
			if w.Ships[i].Trip != nil || w.Ships[i].Propellant != before[i].Propellant {
				t.Errorf("%s: %s flew", name, w.Ships[i].Name)
			}
		}
		if len(w.Events) != events {
			t.Errorf("%s: events changed", name)
		}
	}

	// Each liner alone could load, but not both.
	w, _ := fleetWorld()
	home := &w.Colonies[0]
	a, b := warship(w, caravel).ID, warship(w, caravel).ID
	for _, id := range []ShipID{a, b} {
		w.Ship(id).Fleet, w.Ship(id).Colonists = 2, 0
	}
	room := w.Ship(a).Stats.PeopleCapacity()
	home.Pops = []Pop{{Species: "human", Size: 2*room + room/2}}
	load := FleetOrder{Fleet: 2, Orders: []Command{LoadColonists{Ship: a}, LoadColonists{Ship: b}}}
	if applyNow(w, load) == nil || home.Population() != 2*room+room/2 || w.Ship(a).Colonists != 0 {
		t.Errorf("a refused load took people: %d at home, %d aboard", home.Population(), w.Ship(a).Colonists)
	}
	home.Pops[0].Size = 4 * room
	if err := applyNow(w, load); err != nil || home.Population() != 2*room || w.Ship(b).Colonists != room {
		t.Errorf("load: %v, %d at home, %d aboard", err, home.Population(), w.Ship(b).Colonists)
	}
}

// A ship in tow goes along with a tug of its fleet.
func TestFleetTow(t *testing.T) {
	w, tug, wreck := tugWorld()
	w.Ship(tug).Fleet, w.Ship(wreck).Fleet = 1, 1
	applyNow(w, TowShip{Tug: tug, Target: wreck})
	if err := applyNow(w, moves([]ShipID{tug, wreck}, 2)); err != nil {
		t.Fatal(err)
	}
	if s := w.Ship(wreck); s.Trip == nil || *s.Trip != *w.Ship(tug).Trip {
		t.Error("the ship in tow did not go along")
	}
}

// In warp the slowest drive counts too.
func TestFleetWarp(t *testing.T) {
	w := twoSystems()
	slow, fast := scout(w).ID, scout(w).ID
	w.Ship(fast).Stats.WarpSpeed *= 2
	w.Ship(slow).Fleet, w.Ship(fast).Fleet = 1, 1
	if err := applyNow(w, FleetOrder{Fleet: 1, Orders: []Command{SendToSystem{Ship: slow, System: 1}, SendToSystem{Ship: fast, System: 1}}}); err != nil {
		t.Fatal(err)
	}
	a, b := w.Ship(slow).Trip, w.Ship(fast).Trip
	if a.Arrive != b.Arrive || *a.FTL != *b.FTL {
		t.Errorf("they arrive at %v and %v", a.Arrive, b.Arrive)
	}
}
