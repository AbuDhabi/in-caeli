package sim

import (
	"math"
	"testing"
)

// terraformer returns the unsettled Mars of solarWorld with thin air, and a
// ship with a terraformer module and the given others in its orbit.
func terraformer(t *testing.T, parts ...Part) (*World, *Ship) {
	t.Helper()
	w := solarWorld()
	b := &w.Bodies[2]
	b.Mass, b.Radius = 0.107*EarthMass, 0.532*EarthRadius
	b.Pressure, b.Composition = 0.006*StandardAtmosphere, "CO₂"
	w.updateClimate(b)
	w.rateBody(b)
	cl := fitted(w, append(parts, Part{CompTerraformer, 1}, Part{CompFusionDrive, 4}, Part{CompTank, 40}, Part{CompReactor, 3})...)
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Body = 2
	return w, s
}

// A terraformer changes the air without people, as 50 000 workers would. A crew
// is stranded and dies.
func TestDeployTerraformer(t *testing.T) {
	for _, parts := range [][]Part{{{CompAutomation, 1}}, {{CompAutomation, 1}, {CompRelay, 1}}, {{CompQuarters, 1}, {CompSupplies, 1}}} {
		w, s := terraformer(t, parts...)
		id, crew, relay := s.ID, int64(s.Crew), s.Stats.Relay
		if (crew > 0) != (parts[0].Component == CompQuarters) {
			t.Fatalf("crew of %d", crew)
		}
		if err := applyNow(w, DeployTerraformer{Ship: id}); err != nil {
			t.Fatal(err)
		}
		c := w.SurfaceColony(2)
		if c == nil || w.Ship(id) != nil {
			t.Fatal("no colony, or the ship is still there")
		}
		if !c.Outpost || c.Population() != crew || c.Infrastructure != 0 || !c.Has(Processor) || c.Has(Relay) != relay {
			t.Errorf("relay %v: %+v", relay, c)
		}
		area := w.Bodies[2].area()
		if got, want := w.TerraformEffort(c), math.Sqrt(50)/area; !near(got, want) {
			t.Errorf("effort %g, want %g", got, want)
		}
		before := w.Bodies[2].atm()
		runDays(w, 60)
		c = w.SurfaceColony(2)
		if w.Bodies[2].atm() <= before || c.Infrastructure != 0 || crew > 0 && (c.Population() >= crew || !c.Failing) {
			t.Errorf("after two months: %g atm from %g, %+v", w.Bodies[2].atm(), before, c)
		}
		runDays(w, 10*360)
		if c = w.SurfaceColony(2); c.Population() != 0 || c.Infrastructure != 0 || w.TerraformEffort(c) == 0 || math.IsNaN(c.Stability+c.Loyalty) {
			t.Errorf("after ten years: %+v", c)
		}
		if c.Facilities[Processor] = false; w.TerraformEffort(c) != 0 {
			t.Error("works without its processor")
		}
	}
}

func TestDeployRefused(t *testing.T) {
	for _, tt := range []struct {
		name  string
		setup func(w *World, s *Ship)
	}{
		{"a giant", func(w *World, s *Ship) { w.Bodies[2].Kind = KindGasGiant }},
		{"a processor", func(w *World, s *Ship) { s.Body = 1; w.Colonies[0].Facilities[Processor] = true }},
		{"a colony of others", func(w *World, s *Ship) { s.Body = 1; w.Colonies[0].Owner = 1 }},
		{"another terraformer", func(w *World, s *Ship) {
			w.Colonies = append(w.Colonies, Colony{ID: 1, Body: 2, Outpost: true, Facilities: [NumFacilityTypes]bool{Processor: true}})
		}},
		{"soldiers aboard", func(w *World, s *Ship) { s.Marines = 1000 }},
		{"passengers aboard", func(w *World, s *Ship) { s.Colonists = 10 }},
		{"no module", func(w *World, s *Ship) { s.Stats.Terraforms = false }},
	} {
		w, s := terraformer(t)
		tt.setup(w, s)
		id, n := s.ID, len(w.Colonies)
		if applyNow(w, DeployTerraformer{Ship: id}) == nil || w.Ship(id) == nil || len(w.Colonies) != n {
			t.Errorf("%s: deployed", tt.name)
		}
	}
}

// A colony gets the processor, the relay and the crew at once.
func TestDeployAtColony(t *testing.T) {
	w, s := terraformer(t, Part{CompQuarters, 1}, Part{CompSupplies, 1}, Part{CompRelay, 1})
	if err := applyNow(w, FoundColony{Ship: shipAtMars(w, ark)}); err != nil {
		t.Fatal(err)
	}
	c := w.SurfaceColony(2)
	c.Facilities[Relay] = false
	c.Queue = []BuildItem{{Type: Shipyard}, {Type: Processor}, {Type: Relay}}
	s = w.Ship(1)
	people, crew := c.Population(), int64(s.Crew)
	if err := applyNow(w, DeployTerraformer{Ship: s.ID}); err != nil {
		t.Fatal(err)
	}
	c = w.SurfaceColony(2)
	if len(w.Colonies) != 2 || len(w.Ships) != 0 || c.Outpost || !c.Has(Processor) || !c.Has(Relay) || len(c.Queue) != 1 || crew == 0 || c.Population() != people+crew {
		t.Errorf("%d colonies, %d ships, %+v", len(w.Colonies), len(w.Ships), c)
	}
}

// Nobody can settle at a deployed terraformer until a colony ship comes, also
// on a world that has become habitable. The colony keeps the processor.
func TestUpgradeTerraformer(t *testing.T) {
	for _, loaded := range []bool{true, false} {
		w, s := terraformer(t)
		if err := applyNow(w, DeployTerraformer{Ship: s.ID}); err != nil {
			t.Fatal(err)
		}
		stranded := w.Colonies[1].Population()
		if err := w.Apply(SetAirTarget{Colony: 1, Target: AirPressure, Value: 2}); err != nil {
			t.Fatal(err)
		}
		id := shipAtMars(w, ark)
		s = w.Ship(id)
		w.Bodies[2].Habitability = 50
		if (Settle{Ship: id, Colony: 1}).apply(w) == nil || w.canTake(&w.Colonies[1], 1, 0) {
			t.Error("people settled at a terraformer")
		}
		w.Bodies[2].Habitability = 0
		if !loaded {
			s.Colonists, s.Crew = 0, 0
		}
		want := s.Colonists + int64(s.Crew) + stranded
		if err := applyNow(w, FoundColony{Ship: id}); err != nil {
			t.Fatal(err)
		}
		c := w.SurfaceColony(2)
		if len(w.Colonies) != 2 || c.ID != 1 || c.Outpost || c.Population() != want || c.Infrastructure < 11000 ||
			!c.Has(Processor) || !c.Has(Relay) || c.Air[AirPressure] != (AirSetting{true, 2}) {
			t.Errorf("loaded %v: %d colonies, %+v", loaded, len(w.Colonies), c)
		}
		if c.Share[JobLifeSupport] = 0; w.TerraformEffort(c) != 0 {
			t.Error("the processor still runs without workers")
		}
		if applyNow(w, FoundColony{Ship: shipAtMars(w, ark)}) == nil {
			t.Error("founded a second colony")
		}
	}
}

// A terraformer sent to a world deploys when it arrives.
func TestDeployOnArrival(t *testing.T) {
	w, s := terraformer(t, Part{CompAutomation, 1})
	id := s.ID
	s.Body, s.Propellant = 1, s.Stats.Propellant
	w.Bodies[2].Orbit.MeanAnomaly0 = 0
	for _, cmd := range []Command{MoveShip{Ship: id, Target: 2}, OnArrival{Ship: id, Task: Task{Kind: TaskDeploy}}} {
		if err := w.Apply(cmd); err != nil {
			t.Fatal(err)
		}
	}
	arrive(t, w, id)
	if c := w.SurfaceColony(2); c == nil || !c.Outpost || w.Ship(id) != nil {
		t.Errorf("not deployed: %+v", c)
	}
}
