package game

import (
	"fmt"
	"slices"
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
	if ls := strings.Join(classLines(w, &cl), "\n"); !strings.Contains(ls, "Supplies    730 days for 10000 awake") {
		t.Errorf("no supplies for the colonists in\n%s", ls)
	}
}

// The numbers of an automated ship name the people it carries and what its
// crew quarters and stores are good for, in the designer and in flight.
func TestAutomatedShipPeople(t *testing.T) {
	w := testGame(t, 1280, 720, 1).world
	for _, tt := range []struct {
		name   string
		module sim.ComponentType
		aboard sim.Ship
		class  []string
		ship   []string
	}{
		{"construction", sim.CompConstruction, sim.Ship{},
			[]string{"Supplies    unused, nobody aboard is awake"},
			[]string{"Supplies    100% full, nobody aboard is awake"}},
		{"colony", sim.CompColony, sim.Ship{Colonists: 5000},
			[]string{"Colonists   up to 10000", "Supplies    730 days for 10000 awake"},
			[]string{"Colonists   5000 of 10000", "Supplies    1461 days for 5000 awake"}},
		{"empty liner", sim.CompPassenger, sim.Ship{},
			[]string{"Passengers  up to 10000", "Supplies    730 days for 10000 awake"},
			[]string{"Passengers  0 of 10000", "Supplies    100% full, nobody aboard is awake"}},
		{"cryo colony", sim.CompCryoColony, sim.Ship{Colonists: 10000},
			[]string{"Colonists   up to 10000", "Supplies    unused, nobody aboard is awake", "  10000 in cryo use none"},
			[]string{"Colonists   10000 of 10000", "Supplies    100% full, nobody aboard is awake", "  10000 in cryo use none"}},
		{"troops", sim.CompTroopBay, sim.Ship{Marines: 1000},
			[]string{"Soldiers    up to 1000", " days for 1000 awake"},
			[]string{"Soldiers    1,000 of 1,000", " days for 1000 awake"}},
	} {
		cl := sim.ShipClass{Name: "Probe", Parts: []sim.Part{{Component: sim.CompThermalRocket, Count: 1}, {Component: sim.CompTank, Count: 1},
			{Component: sim.CompQuarters, Count: 1}, {Component: sim.CompSupplies, Count: 1}, {Component: sim.CompAutomation, Count: 1}, {Component: tt.module, Count: 1}}}
		w.FitStructure(&cl, true, true)
		crew := 2 + sim.ShipComponents[tt.module].Crew
		ls := strings.Join(classLines(w, &cl), "\n")
		for _, want := range append(tt.class, fmt.Sprintf("Crew        0, automation replaces %d", crew), "  20 berths unused") {
			if !strings.Contains(ls, want) {
				t.Errorf("%s class: no %q in\n%s", tt.name, want, ls)
			}
		}
		s := tt.aboard
		s.Stats = cl.Stats()
		s.Supplies = s.Stats.Supplies
		ls = shipDetails(w, &s)
		for _, want := range append(tt.ship, "Crew        0, automated") {
			if !strings.Contains(ls, want) {
				t.Errorf("%s ship: no %q in\n%s", tt.name, want, ls)
			}
		}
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

// The designer warns of a warp drive without a relay, and still saves it.
func TestNoRelayWarning(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	s := g.screens[navFleets].(*fleetsScreen)
	for _, tt := range []struct {
		warp, relay int
		want        bool
	}{{0, 0, false}, {0, 1, false}, {1, 1, false}, {1, 0, true}} {
		s.design(sim.ShipClass{Name: "Probe", Parts: []sim.Part{{Component: sim.CompThermalRocket, Count: 1}, {Component: sim.CompTank, Count: 1},
			{Component: sim.CompWarpTank, Count: 1}, {Component: sim.CompReactor, Count: 1}, {Component: sim.CompAutomation, Count: 1}}})
		s.setModule(sim.CompWarpDrive, tt.warp)
		s.setModule(sim.CompRelay, tt.relay)
		its, _ := s.designItems()
		i := slices.IndexFunc(its, func(it item) bool { return it.text == noRelay })
		if (i >= 0) != tt.want {
			t.Errorf("%d warp drives, %d relays: warning %v", tt.warp, tt.relay, i >= 0)
		}
		if i >= 0 && g.fitText(its[i]) != noRelay {
			t.Errorf("cut to %q", g.fitText(its[i]))
		}
		if err := g.world.ValidateClass(s.draft); err != nil {
			t.Error(err)
		}
	}
}

// TestRecyclingLines checks what the designer and the details say about people
// whom waste recycling feeds.
func TestRecyclingLines(t *testing.T) {
	w := testGame(t, 1280, 720, 1).world
	for _, tt := range []struct {
		modules int
		class   string
		ship    string
	}{
		{100, "Supplies    912 days for 10000 awake\n  Recycling feeds 2000 of them", "Supplies    2433 days for 5000 awake\n  Recycling feeds 2000 of them"},
		{250, "Supplies    1460 days for 10000 awake\n  Recycling feeds 5000 of them", "Supplies    unused, recycling feeds all 5000 awake"},
		{500, "Supplies    unused, recycling feeds all 10000 awake", "Supplies    unused, recycling feeds all 5000 awake"},
	} {
		cl := sim.ShipClass{Name: "Probe", Parts: []sim.Part{{Component: sim.CompThermalRocket, Count: 1}, {Component: sim.CompTank, Count: 1},
			{Component: sim.CompAutomation, Count: 1}, {Component: sim.CompPassenger, Count: 1}, {Component: sim.CompRecycling, Count: tt.modules}}}
		w.FitStructure(&cl, true, true)
		if ls := strings.Join(classLines(w, &cl), "\n"); !strings.Contains(ls, tt.class) {
			t.Errorf("%d modules, class: no %q in\n%s", tt.modules, tt.class, ls)
		}
		s := sim.Ship{Stats: cl.Stats(), Colonists: 5000}
		s.Supplies = s.Stats.Supplies
		if ls := shipDetails(w, &s); !strings.Contains(ls, tt.ship) || strings.Contains(ls, "cryo") {
			t.Errorf("%d modules, ship: no %q in\n%s", tt.modules, tt.ship, ls)
		}
	}
}

// The designer warns of a terraformer with a crew, and still saves it.
func TestStrandedWarning(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	s := g.screens[navFleets].(*fleetsScreen)
	g.world.Research.Known[sim.TechAtmosphericProcessors] = true
	g.world.Research.Known[sim.TechAutonomousProbes] = true
	for _, tt := range []struct {
		terraformers, automation int
		want                     bool
	}{{0, 0, false}, {1, 0, true}, {1, 1, false}} {
		s.design(sim.ShipClass{Name: "Gardener", Parts: []sim.Part{{Component: sim.CompThermalRocket, Count: 1}, {Component: sim.CompTank, Count: 1},
			{Component: sim.CompReactor, Count: 2}, {Component: sim.CompQuarters, Count: 1}, {Component: sim.CompSupplies, Count: 1}}})
		s.setModule(sim.CompAutomation, tt.automation)
		s.setModule(sim.CompTerraformer, tt.terraformers)
		its, _ := s.designItems()
		i := slices.IndexFunc(its, func(it item) bool { return it.text == stranded })
		if (i >= 0) != tt.want {
			t.Errorf("%d terraformers, %d automation: warning %v", tt.terraformers, tt.automation, i >= 0)
		}
		if i >= 0 && g.fitText(its[i]) != stranded {
			t.Errorf("cut to %q", g.fitText(its[i]))
		}
		if err := g.world.ValidateClass(s.draft); err != nil {
			t.Error(err)
		}
	}
}

// The buttons of a module row empty it or set what the design needs, and fit
// beside the names.
func TestModuleButtons(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	for i := range g.world.Research.Known {
		g.world.Research.Known[i] = true
	}
	g.current = navFleets
	g.relayout()
	s := g.screens[navFleets].(*fleetsScreen)
	s.design(sim.ShipClass{Name: "Probe", Parts: []sim.Part{{Component: sim.CompThermalRocket, Count: 1}, {Component: sim.CompTank, Count: 40}}})
	press := func(module sim.ComponentType, button string) {
		t.Helper()
		its, _ := s.designItems()
		i := slices.IndexFunc(its, func(it item) bool { return strings.HasSuffix(it.text, "  "+sim.ShipComponents[module].Name) })
		for _, it := range its {
			if i >= 0 && it.r.Y == its[i].r.Y && it.r.X > its[i].r.X && it.text == button {
				it.do()
				return
			}
		}
		t.Fatalf("no button %q for %s", button, sim.ShipComponents[module].Name)
	}
	press(sim.CompQuarters, "Optimal")
	press(sim.CompSupplies, "Optimal")
	press(sim.CompReactor, "Optimal")
	if err := g.world.ValidateClass(s.draft); err != nil {
		t.Error(err)
	}
	s.setModule(sim.CompHull, 100)
	press(sim.CompHull, "Optimal")
	press(sim.CompTank, "0")
	if n := s.draft.Count(sim.CompTank); n != 0 || s.hullsByHand || s.draft.Count(sim.CompHull) != 1 {
		t.Errorf("%d tanks, %d hulls, by hand %v", n, s.draft.Count(sim.CompHull), s.hullsByHand)
	}
	s.automationByHand = true
	press(sim.CompAutomation, "Optimal")
	if s.automationByHand || s.draft.Count(sim.CompAutomation) != 1 {
		t.Errorf("%d automation modules, by hand %v", s.draft.Count(sim.CompAutomation), s.automationByHand)
	}
	for m := range sim.NumComponents {
		if sim.HasOptimal(m) != (optimalTips[m] != "") {
			t.Errorf("tooltip of %s", sim.ShipComponents[m].Name)
		}
	}
	for _, sz := range layoutSizes {
		g := testGame(t, sz.w, sz.h, sz.scale)
		for i := range g.world.Research.Known {
			g.world.Research.Known[i] = true
		}
		g.current = navFleets
		g.relayout()
		g.world.DesignAuto = sim.Manual // the list of suggestions does not scroll
		s := g.screens[navFleets].(*fleetsScreen)
		s.design(sim.ShipClass{Name: "Probe"})
		for _, s.modules = range []float64{0, 10, 20, 30, 1000} {
			its, _ := s.designItems()
			for _, it := range its {
				if module := it.r.X > g.frame.main.X+designShares[0]*g.frame.main.W && it.r.X+it.r.W < g.frame.main.X+(1-designShares[2])*g.frame.main.W; module && sz.name != "small" && g.fitText(it) != it.text {
					t.Errorf("%s: %q cut to %q", sz.name, it.text, g.fitText(it))
				}
			}
			checkLayout(t, sz.name, its, g.frame.main)
		}
	}
}
