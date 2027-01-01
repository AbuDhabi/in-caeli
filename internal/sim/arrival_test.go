package sim

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// arrivalWorld returns a world with a colony on Mars near Earth, and a new ship
// of parts at home.
func arrivalWorld(t *testing.T, parts ...Part) (*World, *Ship) {
	t.Helper()
	w := marsColony(t)
	w.Bodies[2].Orbit.MeanAnomaly0 = 0
	w.Colonies[1].Infrastructure = 1e6
	parts = append(parts, Part{CompFusionDrive, 2}, Part{CompTank, 40}, Part{CompReactor, 2}, Part{CompQuarters, 10}, Part{CompSupplies, 200})
	cl := fitted(w, parts...)
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Propellant = s.Stats.Propellant
	return w, s
}

// Each order for the arrival is offered to ships that can use it, and carried
// out in the hour they arrive.
func TestOnArrival(t *testing.T) {
	for _, tt := range []struct {
		name  string
		part  ComponentType
		setup func(w *World, s *Ship)
		task  Task
		done  func(w *World, s *Ship) bool
	}{
		{"settle", CompPassenger, func(w *World, s *Ship) { s.Colonists = 500 }, Task{Kind: TaskSettle, Colony: 1},
			func(w *World, s *Ship) bool { return s.Colonists == 0 }},
		{"load people", CompPassenger, func(w *World, s *Ship) { w.Colonies[1].Pops[0].Size = 50000; s.Colonists = 0 }, Task{Kind: TaskBoard, Colony: 1},
			func(w *World, s *Ship) bool { return s.Colonists == 10000 }},
		{"unload goods", CompCargo, func(w *World, s *Ship) { s.Cargo, s.CargoFrom = 500, 1 }, Task{Kind: TaskUnload, Colony: 1},
			func(w *World, s *Ship) bool { return s.Cargo == 0 && w.Colonies[1].Foreign > 400 }},
		{"load goods", CompCargo, func(w *World, s *Ship) { w.Colonies[1].Goods = 700 }, Task{Kind: TaskLoadGoods, Colony: 1},
			func(w *World, s *Ship) bool { return s.Cargo >= 700 && s.CargoFrom == 2 }},
		{"land", CompTroopBay, func(w *World, s *Ship) { s.Marines = 1000 }, Task{Kind: TaskLand, Colony: 1},
			func(w *World, s *Ship) bool { return s.Marines == 0 && w.Colonies[1].Marines == 1000 }},
		{"load marines", CompTroopBay, func(w *World, s *Ship) { w.Colonies[1].Marines = 1000 }, Task{Kind: TaskLoadTroops, Colony: 1, Unit: UnitMarines},
			func(w *World, s *Ship) bool { return s.Marines == 1000 && w.Colonies[1].Marines == 0 }},
		{"scrap", CompCargo, func(w *World, s *Ship) { w.Colonies[1].Facilities[Shipyard] = true }, Task{Kind: TaskScrap, Colony: 1},
			func(w *World, s *Ship) bool { return s == nil }},
		{"tow", CompTug, func(w *World, s *Ship) {
			w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Mars habitat 1", Body: 2, Type: StandardHabitat})
		}, Task{Kind: TaskTow, Colony: 2}, func(w *World, s *Ship) bool { return w.Colonies[2].TowedBy == s.ID }},
		{"refuel", CompRefueling, func(w *World, s *Ship) {
			w.Ships = append(w.Ships, Ship{ID: 99, Name: "Dry", Body: 2, Stats: ClassStats{Propellant: 1000 * tonne}})
		}, Task{Kind: TaskRefuel}, func(w *World, s *Ship) bool { return w.Ship(99).Propellant == 1000*tonne }},
		{"nothing", CompPassenger, func(w *World, s *Ship) { s.Colonists = 500 }, Task{},
			func(w *World, s *Ship) bool { return s.Colonists == 500 }},
	} {
		w, s := arrivalWorld(t, Part{tt.part, 1})
		id := s.ID
		tt.setup(w, s)
		s = w.Ship(id) // setup may have added ships
		if w.Apply(OnArrival{Ship: id, Task: tt.task}) == nil {
			t.Errorf("%s: a ship in orbit took it", tt.name)
		}
		if err := w.Apply(MoveShip{Ship: id, Target: 2}); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if !slices.Contains(w.ArrivalTasks(s), tt.task) {
			t.Errorf("%s: not offered: %v", tt.name, w.ArrivalTasks(s))
		}
		if err := w.Apply(OnArrival{Ship: id, Task: tt.task}); err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		arrive(t, w, id)
		if s = w.Ship(id); !tt.done(w, s) || s != nil && s.Task != (Task{}) {
			t.Errorf("%s: not done: %+v", tt.name, s)
		}
	}
}

// Orders that a ship cannot carry out are refused, and one that has become
// impossible on the way is reported.
func TestOnArrivalRefused(t *testing.T) {
	w, s := arrivalWorld(t, Part{CompCargo, 1})
	applyNow(w, MoveShip{Ship: s.ID, Target: 2})
	for _, task := range []Task{{Kind: TaskColonize}, {Kind: TaskSettle, Colony: 1}, {Kind: TaskLand, Colony: 1}, {Kind: TaskCapture}, {Kind: TaskCopy},
		{Kind: TaskBombard}, {Kind: TaskScrap, Colony: 1}, {Kind: TaskTow, Colony: 1}, {Kind: TaskUnload, Colony: 0}, {Kind: TaskLoadGoods, Colony: 99},
		{Kind: TaskLoadTroops, Colony: 1, Unit: UnitArmy}, {Kind: TaskResettle, Colony: 1}} {
		if w.Apply(OnArrival{Ship: s.ID, Task: task}) == nil {
			t.Errorf("%+v accepted", task)
		}
	}
	if work, err := w.ArrivalWork(s, Task{Kind: TaskUnload, Colony: 1}); work || err != nil {
		t.Errorf("an empty freighter: work %v, %v", work, err)
	}
	if err := w.Apply(OnArrival{Ship: s.ID, Task: Task{Kind: TaskLoadGoods, Colony: 1}}); err != nil {
		t.Fatal(err)
	}
	s.Cargo, s.CargoFrom = 100, 1
	arrive(t, w, s.ID)
	if e := w.Events[len(w.Events)-1]; e.Kind != EventOrderFailed || !strings.Contains(e.Text, "at Mars") || s.Task != (Task{}) {
		t.Errorf("last event %q, task %+v", e.Text, s.Task)
	}
}

// An order cancelled or changed before the ship leaves costs nothing; later the
// ship turns back.
func TestCancelOrder(t *testing.T) {
	w, s := arrivalWorld(t, Part{CompPassenger, 1})
	s.Colonists = 500
	home, id := *s, s.ID
	if w.Apply(CancelOrder{Ship: id}) == nil {
		t.Error("cancelled nothing")
	}
	applyNow(w, MoveShip{Ship: id, Target: 2})
	direct := s.Propellant
	applyNow(w, OnArrival{Ship: id, Task: Task{Kind: TaskSettle, Colony: 1}})
	if err := w.Apply(CancelOrder{Ship: id}); err != nil || !reflect.DeepEqual(*s, home) {
		t.Errorf("before it left: %v\n%+v, want\n%+v", err, *s, home)
	}
	// Another destination first, and back to where it is.
	applyNow(w, MoveShip{Ship: id, Target: 0})
	if err := applyNow(w, MoveShip{Ship: id, Target: 2}); err != nil || s.Propellant != direct {
		t.Errorf("changed before it left: %v, %g kg left, want %g", err, s.Propellant, direct)
	}
	if err := applyNow(w, MoveShip{Ship: id, Target: 1}); err != nil || !reflect.DeepEqual(*s, home) {
		t.Errorf("sent to where it is: %v, %+v", err, *s)
	}

	applyNow(w, MoveShip{Ship: id, Target: 2})
	applyNow(w, OnArrival{Ship: id, Task: Task{Kind: TaskSettle, Colony: 1}})
	runDays(w, 2)
	left := s.Propellant
	if err := w.Apply(CancelOrder{Ship: id}); err != nil || s.Trip == nil || s.Trip.Target != 1 || s.Task != (Task{}) || s.Propellant >= left {
		t.Fatalf("under way: %v, trip %+v, task %+v", err, s.Trip, s.Task)
	}
	if w.Apply(CancelOrder{Ship: id}) == nil {
		t.Error("cancelled the way back")
	}
	if arrive(t, w, id); s.Body != 1 || s.Colonists != 500 {
		t.Errorf("at %d with %d aboard", s.Body, s.Colonists)
	}
}

// A habitat in tow stays where it is if its tug does not leave after all.
func TestCancelTow(t *testing.T) {
	w, s := arrivalWorld(t, Part{CompTug, 1})
	w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Earth habitat 1", Body: 1, Type: StandardHabitat, Pops: []Pop{{Species: "human", Size: 1000}}})
	w.startJobs(&w.Colonies[2])
	before := w.Colonies[2].Share
	if err := applyNow(w, TowHabitat{Tug: s.ID, Colony: 2}); err != nil {
		t.Fatal(err)
	}
	if err := applyNow(w, MoveShip{Ship: s.ID, Target: 2}); err != nil || w.Colonies[2].Body == 1 {
		t.Fatalf("not under way: %v", err)
	}
	if err := applyNow(w, CancelOrder{Ship: s.ID}); err != nil {
		t.Fatal(err)
	}
	if c := &w.Colonies[2]; c.Body != 1 || c.Share != before || c.TowedBy != s.ID {
		t.Errorf("habitat at %d, jobs %v, want %v, towed by %d", c.Body, c.Share, before, c.TowedBy)
	}
}

// A ship is sent to the refinery or giant that it reaches first.
func TestRefuelShip(t *testing.T) {
	w, s := arrivalWorld(t, Part{CompCargo, 1})
	for i, a := range []float64{20 * AU, 3 * AU} {
		w.Bodies = append(w.Bodies, Body{ID: BodyID(3 + i), Name: "Giant", Kind: KindGasGiant, Orbit: Orbit{A: a, GM: SolarGM}})
	}
	w.startSurveys()
	w.Colonies[0].Facilities[Refinery], w.Colonies[1].Facilities[Refinery] = true, false
	if w.Apply(RefuelShip{Ship: s.ID}) == nil {
		t.Error("left a refinery for a refinery")
	}
	if w.Apply(RefuelShip{Ship: s.ID, Giant: true}) == nil {
		t.Error("went to a giant without scoops")
	}
	s.Stats.Scoop = 50
	if err := w.Apply(RefuelShip{Ship: s.ID, Giant: true}); err != nil || s.Trip.Target != 4 {
		t.Errorf("to a giant: %v, %+v", err, s.Trip)
	}
	applyNow(w, CancelOrder{Ship: s.ID})
	s.Body = 2
	if err := w.Apply(RefuelShip{Ship: s.ID}); err != nil || s.Trip.Target != 1 {
		t.Errorf("to a refinery: %v, %+v", err, s.Trip)
	}
	w.Colonies[0].Facilities[Refinery] = false
	if w.Apply(RefuelShip{Ship: s.ID}) == nil {
		t.Error("found a refinery where there is none")
	}
}
