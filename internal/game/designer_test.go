package game

import (
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// Hulls and automation follow the design until the player sets them, and
// again once they are set to 0.
func TestDesignFollows(t *testing.T) {
	s := fleetsScreen{g: &Game{world: &sim.World{}}}
	s.design(sim.ShipClass{Name: "New class"})
	check := func(what string, hulls, automation int) {
		t.Helper()
		if h, a := s.draft.Count(sim.CompHull), s.draft.Count(sim.CompAutomation); h != hulls || a != automation {
			t.Errorf("%s: %d hulls, %d automation modules, want %d and %d", what, h, a, hulls, automation)
		}
	}
	check("empty", 1, 0)
	s.setModule(sim.CompColony, 1) // 10 000 t
	check("colony", 80, 0)
	s.setModule(sim.CompAutomation, 1) // 13 t of it need one hull more
	check("automated", 81, 12)
	s.setModule(sim.CompHull, 90)
	s.setModule(sim.CompAutomation, 20)
	s.setModule(sim.CompColony, 2)
	check("by hand", 90, 20)
	s.setModule(sim.CompHull, 0)
	s.setModule(sim.CompAutomation, 0)
	check("handed back", 160, 0)
	s.design(sim.ShipClass{Parts: []sim.Part{{Component: sim.CompHull, Count: 5}, {Component: sim.CompTank, Count: 1}}})
	s.setModule(sim.CompTank, 2)
	check("a copy with more hulls than it needs", 5, 0)
}

// An automated ship needs supplies only for the people it can carry.
func TestAutomatedClassSupplies(t *testing.T) {
	w := &sim.World{}
	cl := sim.ShipClass{Name: "Probe ark", Parts: []sim.Part{{Component: sim.CompThermalRocket, Count: 1},
		{Component: sim.CompTank, Count: 1}, {Component: sim.CompAutomation, Count: 1}}}
	w.FitStructure(&cl, true, true)
	if ls := strings.Join(classLines(w, &cl), "\n"); strings.Contains(ls, "Supplies") {
		t.Errorf("supplies without people in\n%s", ls)
	}
	cl.Set(sim.CompColony, 1)
	w.FitStructure(&cl, true, true)
	if ls := strings.Join(classLines(w, &cl), "\n"); !strings.Contains(ls, "Supplies    730 days") {
		t.Errorf("no supplies for the colonists in\n%s", ls)
	}
}

func TestClassLines(t *testing.T) {
	cl := sim.StartingClasses()[1] // Ark colony ship
	ls := strings.Join(classLines(&sim.World{}, &cl), "\n")
	for _, want := range []string{"Dry mass", "Delta-v", "Crew", "Colonists", "Price"} {
		if !strings.Contains(ls, want) {
			t.Errorf("no %q in\n%s", want, ls)
		}
	}
}
