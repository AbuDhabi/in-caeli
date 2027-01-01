package sim

import (
	"bytes"
	"testing"
)

// TestAutoColonize checks where colony ships go by themselves: to the most
// habitable world, in their system or wherever they can get to, and nowhere
// unless told to.
func TestAutoColonize(t *testing.T) {
	const moon, mars, far = BodyID(3), BodyID(2), BodyID(5)
	for _, tt := range []struct {
		name   string
		mode   ColonizeMode
		change func(w *World, s *Ship)
		want   BodyID
	}{
		{"never", ColonizeNever, nil, NoBody},
		{"the best in the system", ColonizeSystem, nil, mars},
		{"the best anywhere", ColonizeAnywhere, nil, far},
		{"without colonists", ColonizeAnywhere, func(w *World, s *Ship) { s.Colonists = 0 }, far},
		{"manual", ColonizeAnywhere, func(w *World, s *Ship) { s.Manual = true }, NoBody},
		{"building", ColonizeSystem, func(w *World, s *Ship) { s.Queue = []BuildItem{{Habitat: StandardHabitat}} }, NoBody},
		{"soldiers aboard", ColonizeSystem, func(w *World, s *Ship) { s.Marines = 100 }, NoBody},
		{"no colony module", ColonizeSystem, func(w *World, s *Ship) { s.Stats.Colonists = 0 }, NoBody},
		{"no helium-3", ColonizeAnywhere, func(w *World, s *Ship) { s.WarpFuel = 0 }, mars},
		{"no warp drive", ColonizeAnywhere, func(w *World, s *Ship) { s.Stats.WarpSpeed = 0 }, mars},
		{"system not explored", ColonizeAnywhere, func(w *World, s *Ship) { w.Systems[1].Visited = false }, mars},
		{"supplies for two days", ColonizeAnywhere, func(w *World, s *Ship) {
			s.Stats.Asleep, s.Supplies = 0, 2*float64(s.People())
		}, moon},
		{"equals: the nearest", ColonizeAnywhere, func(w *World, s *Ship) {
			w.Bodies[mars].Habitability, w.Bodies[far].Habitability = 0, 0
			w.Bodies[mars].Mass = 0 // no processor helps any of them
		}, moon},
		{"improvable before nearer", ColonizeAnywhere, func(w *World, s *Ship) {
			w.Bodies[mars].Habitability, w.Bodies[far].Habitability = 0, 0
		}, mars},
		{"a colony there", ColonizeSystem, func(w *World, s *Ship) {
			w.Colonies = append(w.Colonies, Colony{ID: 1, Body: mars, Pops: []Pop{{Species: "human", Size: 1}}})
		}, moon},
		{"another ship on its way", ColonizeSystem, func(w *World, s *Ship) {
			w.Ships = append(w.Ships, Ship{ID: 99, Trip: &Trip{Target: mars}, Task: Task{Kind: TaskColonize}})
		}, moon},
		{"an enemy fleet there", ColonizeSystem, func(w *World, s *Ship) {
			w.Polities = []Polity{{ID: 1, War: true}}
			w.Fleets = []Fleet{testFleet(mars)}
		}, moon},
		{"a known civilization there", ColonizeSystem, func(w *World, s *Ship) {
			w.Polities = []Polity{{ID: 1, Level: 4, Contact: Found}}
			w.Colonies = append(w.Colonies, Colony{ID: 1, Body: mars, Owner: 1, Species: 1, Pops: []Pop{{Size: 1e6}}})
		}, moon},
	} {
		w := twoSystems()
		w.Bodies = append(w.Bodies, Body{ID: moon, Name: "Moon", Kind: KindRocky, Parent: 1, Orbit: Orbit{A: 4e8, GM: 4e14}})
		w.Systems[0].NumBodies = len(w.Bodies)
		if err := w.EnsureSystem(1); err != nil {
			t.Fatal(err)
		}
		w.Systems[1].Visited = true
		w.Bodies[mars].Habitability, w.Bodies[far].Habitability, w.Bodies[moon].Habitability = 10, 50, 0
		for _, cl := range StartingClasses() {
			if cl.Name == "Exodus warp colony ship" {
				w.launch(&w.Colonies[0], &cl, cl.Stats())
			}
		}
		s := &w.Ships[0]
		s.WarpFuel = s.Stats.WarpFuel
		if err := applyNow(w, SetColonize{Ship: s.ID, Mode: tt.mode}); err != nil {
			t.Fatal(err)
		}
		if tt.change != nil {
			tt.change(w, s)
		}
		w.colonization(ColonizeSystem)
		w.colonization(ColonizeAnywhere)
		got := NoBody
		if s = &w.Ships[0]; s.Trip != nil {
			got = s.Trip.Target
		}
		if got != tt.want || (got != NoBody) != (s.Task.Kind == TaskColonize) {
			t.Errorf("%s: sent to %d, want %d, task %+v", tt.name, got, tt.want, s.Task)
		}
	}
}

// A ship founds its colony where it goes or already is, empty if nobody is
// aboard.
func TestAutoColonizeFounds(t *testing.T) {
	for _, atMars := range []bool{false, true} {
		for _, people := range []bool{false, true} {
			w := solarWorld()
			w.Bodies[2].Orbit.MeanAnomaly0 = 0 // Mars near Earth
			id := shipAtMars(w, ark)
			s := w.Ship(id)
			if !atMars {
				s.Body = w.Home
			}
			if !people {
				s.Stats.Automated, s.Stats.Automation, s.Stats.Crew, s.Crew, s.Colonists = true, 1, 0, 0, 0
			}
			if err := applyNow(w, SetColonize{Ship: id, Mode: ColonizeSystem}); err != nil {
				t.Fatal(err)
			}
			w.colonization(ColonizeSystem)
			arrive(t, w, id)
			if c := w.SurfaceColony(2); c == nil || w.Ship(id) != nil || (c.Population() > 0) != people {
				t.Errorf("at Mars %v, people %v: colony %+v, ship %+v", atMars, people, c, w.Ship(id))
			}
		}
	}
}

func TestSetColonize(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, ark)
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	for _, c := range []SetColonize{{Ship: 99}, {Ship: id, Mode: numColonizeModes}, {Ship: w.Ships[1].ID, Mode: ColonizeSystem}} {
		if applyNow(w, c) == nil {
			t.Errorf("%+v accepted", c)
		}
	}
	if err := applyNow(w, SetColonize{Ship: id, Mode: ColonizeAnywhere}); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(&buf); err != nil || got.Ship(id).Colonize != ColonizeAnywhere {
		t.Errorf("after loading: %v", err)
	}
}
