package sim

import (
	"slices"
	"testing"
)

// A tanker fills the tanks of ships at its body, shares what is too little for
// all, and keeps a tenth of its own.
func TestRefuelShips(t *testing.T) {
	const kt = 1000 * tonne
	for _, tt := range []struct {
		name               string
		propellant, helium float64 // aboard the tanker, kg and t; its tanks hold 10 kt and 1000 t
		to                 []ShipID
		change             func(w *World)
		want               [3][2]float64 // propellant and helium-3 of ships 2, 3 and 4 after that
		left               [2]float64    // of the tanker
		fails              bool
	}{
		{"enough", 10 * kt, 1000, nil, nil, [3][2]float64{{2 * kt, 200}, {4 * kt, 0}, {0, 0}}, [2]float64{5 * kt, 800}, false},
		{"too little", 3.5 * kt, 200, nil, nil, [3][2]float64{{1.5 * kt, 100}, {2 * kt, 0}, {0, 0}}, [2]float64{1 * kt, 100}, false},
		{"only helium-3 to spare", 1 * kt, 1000, nil, nil, [3][2]float64{{1 * kt, 200}, {0, 0}, {0, 0}}, [2]float64{1 * kt, 800}, false},
		{"one of them", 10 * kt, 1000, []ShipID{3}, nil, [3][2]float64{{1 * kt, 0}, {4 * kt, 0}, {0, 0}}, [2]float64{6 * kt, 1000}, false},
		{"another tanker", 10 * kt, 1000, []ShipID{4}, nil, [3][2]float64{{1 * kt, 0}, {0, 0}, {5 * kt, 0}}, [2]float64{5 * kt, 1000}, false},
		{"elsewhere or under way", 10 * kt, 1000, nil, func(w *World) {
			w.Ships[1].Body, w.Ships[2].Body, w.Ships[2].Trip = 2, NoBody, &Trip{Target: 1}
		}, [3][2]float64{{1 * kt, 0}, {0, 0}, {0, 0}}, [2]float64{10 * kt, 1000}, false},
		{"nothing to spare", 1 * kt, 100, nil, nil, [3][2]float64{{1 * kt, 0}, {0, 0}, {0, 0}}, [2]float64{1 * kt, 100}, true},
		{"no module", 10 * kt, 1000, nil, func(w *World) { w.Ships[0].Stats.Refuels = false },
			[3][2]float64{{1 * kt, 0}, {0, 0}, {0, 0}}, [2]float64{10 * kt, 1000}, true},
		{"nobody to do it", 10 * kt, 1000, nil, func(w *World) { w.Ships[0].Crew = 0 },
			[3][2]float64{{1 * kt, 0}, {0, 0}, {0, 0}}, [2]float64{10 * kt, 1000}, true},
	} {
		w := solarWorld()
		w.Colonies = nil // nobody else fills tanks
		w.Ships = []Ship{
			{ID: 1, Name: "Tanker", Body: 1, Crew: 2, Propellant: tt.propellant, WarpFuel: tt.helium, Stats: ClassStats{Crew: 2, Refuels: true, Propellant: 10 * kt, WarpFuel: 1000}},
			{ID: 2, Name: "Warp", Body: 1, Propellant: 1 * kt, NextSearch: Year, Stats: ClassStats{Propellant: 2 * kt, WarpFuel: 200}},
			{ID: 3, Name: "Slow", Body: 1, Stats: ClassStats{Propellant: 4 * kt}},
			{ID: 4, Name: "Tanker 2", Body: 1, Stats: ClassStats{Refuels: true, Propellant: 5 * kt}},
		}
		if tt.change != nil {
			tt.change(w)
		}
		if err := (RefuelShips{From: 1, To: tt.to}).apply(w); (err != nil) != tt.fails {
			t.Errorf("%s: %v", tt.name, err)
		}
		same := func(got, want float64) bool { return near(got+1, want+1) } // also for 0
		for i, want := range tt.want {
			if s := &w.Ships[i+1]; !same(s.Propellant, want[0]) || !same(s.WarpFuel, want[1]) {
				t.Errorf("%s: %s has %g kg and %g t, want %v", tt.name, s.Name, s.Propellant, s.WarpFuel, want)
			}
		}
		if s := &w.Ships[0]; !same(s.Propellant, tt.left[0]) || !same(s.WarpFuel, tt.left[1]) {
			t.Errorf("%s: the tanker has %g kg and %g t left, want %v", tt.name, s.Propellant, s.WarpFuel, tt.left)
		}
		if filled := w.Ships[1].WarpFuel > 0; filled != (w.Ships[1].NextSearch == 0) {
			t.Errorf("%s: looks for work again at %v", tt.name, w.Ships[1].NextSearch)
		}
	}
}

// The module is there from the start, and only ships with it refuel others,
// where somebody needs it.
func TestRefuelingModule(t *testing.T) {
	w, s := arrivalWorld(t, Part{CompRefueling, 1})
	if !s.Stats.Refuels || !solarWorld().ComponentAvailable(CompRefueling) {
		t.Errorf("stats %v, known at the start %v", s.Stats.Refuels, solarWorld().ComponentAvailable(CompRefueling))
	}
	if err := w.Apply(MoveShip{Ship: s.ID, Target: 2}); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(w.ArrivalTasks(s), Task{Kind: TaskRefuel}) {
		t.Error("offered with no ship there")
	}
}
