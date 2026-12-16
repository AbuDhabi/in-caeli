package sim

import "testing"

// marsColony founds a small habitat on Mars and returns its ID, with one
// idle freighter at the capital.
func marsColony(t *testing.T, mode AutoMode) *World {
	t.Helper()
	w := solarWorld()
	w.Logistics.Mode = mode
	id := shipAtMars(w, 2, Stockpile{})
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats()) // freighter at home
	return w
}

func runDays(w *World, n int) {
	for range n * 24 {
		w.Tick()
	}
}

func TestLogisticsAutomatic(t *testing.T) {
	w := marsColony(t, Automatic)
	runDays(w, 1)
	f := &w.Ships[0]
	if f.Task.Kind != TaskDeliver || f.Trip == nil || f.Cargo[Food] <= 0 {
		t.Fatalf("freighter not sent: %+v", f.Task)
	}
	carried := f.Cargo[Food]
	arrive := f.Trip.Arrive
	before := w.Colonies[1].Stock[Food]
	for w.Time < arrive+Day {
		w.Tick()
	}
	if got := w.Colonies[1].Stock[Food]; got <= before {
		t.Errorf("Mars food %g, was %g, freighter carried %g", got, before, carried)
	}
	if f.Task.Kind != TaskReturn || f.Cargo.Total() != 0 {
		t.Errorf("freighter after delivery: %+v cargo %g", f.Task, f.Cargo.Total())
	}
}

func TestLogisticsManual(t *testing.T) {
	w := marsColony(t, Manual)
	runDays(w, 5)
	if f := w.Ships[0]; f.Trip != nil || f.Cargo.Total() != 0 || len(w.Logistics.Proposals) != 0 {
		t.Error("goods moved in Manual mode")
	}
}

func TestLogisticsAdvised(t *testing.T) {
	w := marsColony(t, Advised)
	runDays(w, 1)
	if w.Ships[0].Trip != nil || len(w.Logistics.Proposals) == 0 {
		t.Fatalf("advised: trip %v, proposals %v", w.Ships[0].Trip, w.Logistics.Proposals)
	}
	w.Apply(AcceptDeliveries{})
	if w.Ships[0].Task.Kind != TaskDeliver {
		t.Error("accepted proposal not sent")
	}
}

func TestLoadCargo(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats())
	s := &w.Ships[0]
	home := &w.Colonies[0]
	alloys := home.Stock[Alloys]
	if err := w.Apply(LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: 100}); err != nil || s.Cargo[Alloys] != 100 || home.Stock[Alloys] != alloys-100 {
		t.Fatalf("load: %v", err)
	}
	if w.Apply(LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: 1e6}) == nil {
		t.Error("overloaded")
	}
	if err := w.Apply(LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: -40}); err != nil || s.Cargo[Alloys] != 60 {
		t.Errorf("unload: %v", err)
	}
	if w.Apply(LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: -100}) == nil {
		t.Error("unloaded more than carried")
	}
}
