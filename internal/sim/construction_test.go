package sim

import (
	"math"
	"slices"
	"testing"
)

func TestCommands(t *testing.T) {
	add := func(ts ...FacilityType) (cmds []Command) {
		for _, f := range ts {
			cmds = append(cmds, AddBuildItem{Type: f})
		}
		return cmds
	}
	ship := AddShipOrder{Class: 0}
	tests := []struct {
		name    string
		cmds    []Command
		want    []string
		wantErr bool // of the last command
	}{
		{"add", add(AutomatedMine), []string{"automated mine"}, false},
		{"second of the same", add(Refinery, Refinery), []string{"fuel refinery"}, true},
		{"one that stands", add(Shipyard), nil, true},
		{"unknown facility", add(NumFacilityTypes), nil, true},
		{"locked by technology", add(DefenseLaser), nil, true},
		{"unknown colony", []Command{AddBuildItem{Colony: 5, Type: Refinery}}, nil, true},
		{"field generator on a world with a field", add(FieldGenerator), nil, true},
		{"ships and facilities", append(add(Refinery), ship, ship, AddBuildItem{Type: AutomatedMine}), []string{"fuel refinery", "Hull", "Hull", "automated mine"}, false},
		{"remove", append(add(Refinery), ship, RemoveBuildItem{Index: 0}), []string{"Hull"}, false},
		{"remove out of range", append(add(Refinery), RemoveBuildItem{Index: 1}), []string{"fuel refinery"}, true},
		{"move to front", append(add(Refinery, AutomatedMine), ship, MoveBuildItem{From: 2, To: 0}), []string{"Hull", "fuel refinery", "automated mine"}, false},
		{"move to back", append(add(Refinery, AutomatedMine), ship, MoveBuildItem{From: 0, To: 2}), []string{"automated mine", "Hull", "fuel refinery"}, false},
		{"move out of range", append(add(Refinery), MoveBuildItem{From: 0, To: 1}), []string{"fuel refinery"}, true},
	}
	for _, tt := range tests {
		w, c := bareColony(1e9, Shipyard)
		w.grantStartingTechs()
		w.Classes = StartingClasses()[:1]
		w.Classes[0].Name = "Hull"
		w.learn(TechAutomatedMining)
		w.learn(TechSuperconductors)
		var err error
		for _, cmd := range tt.cmds {
			err = w.Apply(cmd)
		}
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: error %v, want error %v", tt.name, err, tt.wantErr)
		}
		var got []string
		for _, it := range c.Queue {
			got = append(got, w.ItemName(&it))
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: queue %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestBuild checks how the industry points of a day are spent: in the order
// of the queue, what one project leaves goes on to the next, and the rest is
// lost. Progress stays with a project that moves.
func TestBuild(t *testing.T) {
	w, c := bareColony(1e9, Shipyard)
	w.Classes = []ShipClass{{Name: "Hull", Parts: []Part{{CompHull, 1}}}}
	day := w.IndustryPoints(c)
	ship := w.Classes[0].Stats().Points
	c.Queue = []BuildItem{
		{Type: Refinery, Progress: w.FacilityPoints(c, Refinery) - day/2},
		{Ship: true, Progress: ship - day/4},
		{Type: Fortifications},
		{Type: AutomatedMine},
	}
	w.build(c)
	if len(w.Ships) != 1 || !c.Has(Refinery) || len(c.Queue) != 2 || !near(c.Queue[0].Progress, day/4) || c.Queue[1].Progress != 0 {
		t.Errorf("%d ships, queue %+v, want the first at %g", len(w.Ships), c.Queue, day/4)
	}
	if err := w.Apply(MoveBuildItem{From: 0, To: 1}); err != nil || !near(c.Queue[1].Progress, day/4) {
		t.Errorf("moved: %v, queue %+v", err, c.Queue)
	}
	c.Queue = nil
	was := c.Infrastructure
	if w.build(c); c.Infrastructure <= was { // the points are not lost
		t.Errorf("infrastructure for %g after %g", c.Infrastructure, was)
	}
	day = w.IndustryPoints(c) // a little more now
	c.Queue = []BuildItem{{Type: Fortifications}}
	if w.build(c); !near(c.Queue[0].Progress, day) {
		t.Errorf("%g points after a day, want %g", c.Queue[0].Progress, day)
	}

	// Ships wait during a blockade and without a shipyard; facilities behind
	// them go first.
	for _, tt := range []struct{ yard, blockaded bool }{{true, true}, {false, false}} {
		c.Facilities[Shipyard], c.Blockaded = tt.yard, tt.blockaded
		c.Queue = []BuildItem{{Ship: true}, {Type: Fortifications}}
		day = w.IndustryPoints(c)
		if w.build(c); c.Queue[0].Progress != 0 || !near(c.Queue[1].Progress, day) {
			t.Errorf("shipyard %v, blockade %v: %+v", tt.yard, tt.blockaded, c.Queue)
		}
		c.Queue = c.Queue[:1]
		if w.build(c); c.Queue[0].Progress != 0 {
			t.Error("a waiting ship got points")
		}
	}

	// Technologies: cheaper facilities, faster ships.
	price, days := w.FacilityPoints(c, Shipyard), w.OrbitalDays(1000, w.IndustryPoints(c))
	w.learn(TechModularConstruction)
	w.learn(TechOrbitalPrinting)
	if got := w.FacilityPoints(c, Shipyard); !near(got, 0.8*price) {
		t.Errorf("modular construction: %g points, want %g", got, 0.8*price)
	}
	if got := w.OrbitalDays(1000, w.IndustryPoints(c)); !near(got, days/1.5) {
		t.Errorf("printed in orbit: %g days, want %g", got, days/1.5)
	}
}

// TestFacilityPrices checks the price table of docs/design/economy.md, and
// that only what works on a whole world is priced by its area.
func TestFacilityPrices(t *testing.T) {
	want := map[FacilityType]float64{Relay: 3000, Shipyard: 50000, Refinery: 20000, Fortifications: 30000, Processor: 200000,
		FieldGenerator: 1000000, PropulsionLaser: 100000, AutomatedMine: 50000, AutomatedLab: 100000, AutomatedFactory: 100000, DefenseLaser: 60000, Munitions: 30000}
	w, c := bareColony(1e9)
	for _, r := range []float64{1, 0.5} {
		w.Bodies[0].Radius = r * EarthRadius
		for f := range NumFacilityTypes {
			p := want[f]
			if f == Processor || f == FieldGenerator {
				p *= r * r
			}
			if got := w.FacilityPoints(c, f); !near(got, p) {
				t.Errorf("%v at %g Earth radii: %g points, want %g", f, r, got, p)
			}
		}
	}
	c.Type = StandardHabitat
	for f := range NumFacilityTypes {
		if got := w.SuitsSite(c, f) == nil; got == (f == Processor || f == FieldGenerator) {
			t.Errorf("%v in a habitat: %v", f, got)
		}
	}
}

func TestTearDown(t *testing.T) {
	w, c := bareColony(1e9, Shipyard, Refinery)
	w.grantStartingTechs()
	c.Queue = []BuildItem{{Type: Fortifications}}
	if err := w.Apply(TearDown{Type: Refinery}); err != nil || c.Has(Refinery) || !c.Has(Shipyard) || c.Queue[0].Progress != 0 {
		t.Errorf("%v, facilities %v, queue %+v", err, c.Facilities, c.Queue)
	}
	for _, cmd := range []TearDown{{Type: Refinery}, {Type: NumFacilityTypes}, {Colony: 5, Type: Shipyard}} {
		if w.Apply(cmd) == nil {
			t.Errorf("%+v accepted", cmd)
		}
	}
	if err := w.Apply(AddBuildItem{Type: Refinery}); err != nil {
		t.Errorf("rebuilding: %v", err)
	}
}

func TestAutomationModes(t *testing.T) {
	for _, mode := range []AutoMode{Manual, Advised, Automatic} {
		w := testWorld()
		c := &w.Colonies[0]
		c.Construction = mode
		runDays(w, 30)
		switch mode {
		case Manual:
			if len(c.Queue) != 0 || len(c.Proposals) != 0 {
				t.Errorf("manual: queue %d, proposals %d", len(c.Queue), len(c.Proposals))
			}
		case Advised:
			if len(c.Queue) != 0 || len(c.Proposals) != 1 {
				t.Fatalf("advised: queue %d, proposals %d", len(c.Queue), len(c.Proposals))
			}
			w.Apply(AddBuildItem{Type: c.Proposals[0].Type})
			if w.Apply(AcceptProposal{Index: 0}) == nil {
				t.Error("accepted what is already queued")
			}
			c.Queue = nil
			if err := w.Apply(AcceptProposal{Index: 0}); err != nil || len(c.Queue) != 1 {
				t.Errorf("accept: %v, queue %d", err, len(c.Queue))
			}
		case Automatic:
			if len(c.Queue) == 0 && c.Facilities == homeFacilities {
				t.Error("automatic: nothing queued or built")
			}
		}
	}
}

// TestAutomationOrder checks what construction automation builds, in turn,
// with every technology known, and what it never builds.
func TestAutomationOrder(t *testing.T) {
	order := func(w *World, c *Colony) (built []FacilityType) {
		only(c)
		c.Pops[0].Size = 1e10 // enough industry for all of it
		w.startJobs(c)
		for range int(NumFacilityTypes) + 1 {
			w.automate(c)
			if len(c.Queue) == 0 {
				break
			}
			built = append(built, c.Queue[0].Type)
			c.Facilities[c.Queue[0].Type] = true
			c.Queue = nil
		}
		return built
	}
	rest := []FacilityType{Shipyard, Refinery, AutomatedMine, Fortifications, DefenseLaser, Munitions}
	world := func() *World {
		w := marsColony(t)
		for id := range w.Research.Known {
			w.Research.Known[id] = TechID(id) != TechRadioprotectiveGenes
		}
		return w
	}

	// Mars, in the system of the capital: no relay, but its air needs work.
	w := world()
	if got, want := order(w, &w.Colonies[1]), append([]FacilityType{Processor}, rest...); !slices.Equal(got, want) {
		t.Errorf("Mars: %v, want %v", got, want)
	}
	// Radiation costs a livable world habitability: a field generator, last.
	w = world()
	b := &w.Bodies[2]
	b.Atmosphere, b.Pressure, b.Oxygen, b.Temperature = AtmThin, 0.7*StandardAtmosphere, 1, 288
	b.Hydrosphere, b.Water, b.MagneticField = HydroOceans, 0.6, false
	w.rateBody(b)
	if got := order(w, &w.Colonies[1]); len(got) == 0 || got[len(got)-1] != FieldGenerator {
		t.Errorf("livable Mars, habitability %d: %v, want a field generator last", b.Habitability, got)
	}
	// In another system than the capital: a relay first.
	w = world()
	w.Bodies[2].System = 1
	if got := order(w, &w.Colonies[1]); len(got) == 0 || got[0] != Relay {
		t.Errorf("far from the capital: %v, want a relay first", got)
	}

	// What takes longer than 50 years is skipped, and nothing is added while
	// anything, a ship too, is queued.
	w = world()
	c := &w.Colonies[1]
	only(c)
	c.Pops[0].Size = 100
	w.startJobs(c)
	if f, ok := w.chooseBuild(c); ok && w.BuildDays(c, f) > maxAutoBuild {
		t.Errorf("queues %v, which takes %.0f days", f, w.BuildDays(c, f))
	}
	c.Pops[0].Size = 1e10
	w.startJobs(c)
	c.Queue = []BuildItem{{Ship: true}}
	if f, ok := w.chooseBuild(c); ok {
		t.Errorf("queues %v behind a ship", f)
	}
}

func TestEvents(t *testing.T) {
	var w World
	w.Time = 5 * Day
	w.event(EventConstructionDone, 0, false, "built %s", "x")
	if w.PauseRequested {
		t.Error("info event paused")
	}
	if e := w.Events[0]; e.Time != 5*Day || e.Text != "built x" {
		t.Errorf("event %+v", e)
	}
	w.event(EventLifeSupport, 0, false, "hunger")
	if !w.PauseRequested {
		t.Error("urgent event did not pause")
	}
	w.PauseRequested = false
	w.AutoPause = map[EventKind]bool{EventLifeSupport: false, EventConstructionDone: true}
	w.event(EventLifeSupport, 0, false, "hunger")
	if w.PauseRequested {
		t.Error("overridden urgent event paused")
	}
	w.event(EventConstructionDone, 0, false, "built")
	if !w.PauseRequested {
		t.Error("overridden info event did not pause")
	}
}

func TestMilestones(t *testing.T) {
	for _, tt := range []struct{ n, below, next int64 }{
		{0, 0, 1}, {1, 1, 2}, {3, 2, 5}, {7, 5, 10}, {8e9, 5e9, 1e10}, {1e10, 1e10, 2e10},
	} {
		if got := milestoneBelow(tt.n); got != tt.below {
			t.Errorf("milestoneBelow(%d) = %d, want %d", tt.n, got, tt.below)
		}
		if got := nextMilestone(tt.below); got != tt.next {
			t.Errorf("nextMilestone(%d) = %d, want %d", tt.below, got, tt.next)
		}
	}
}

func TestShowBuild(t *testing.T) {
	w, c := bareColony(1e6)
	if err := applyNow(w, ShowBuild{Colony: c.ID}); err != nil || !c.HideBuild {
		t.Fatalf("hide: %v, hidden %v", err, c.HideBuild)
	}
	if err := applyNow(w, ShowBuild{Colony: c.ID, Show: true}); err != nil || c.HideBuild {
		t.Errorf("show: %v, hidden %v", err, c.HideBuild)
	}
	if applyNow(w, ShowBuild{Colony: 5}) == nil {
		t.Error("missing colony accepted")
	}
}

func TestShowQueue(t *testing.T) {
	w, c := bareColony(1e6)
	if err := applyNow(w, ShowQueue{Colony: c.ID}); err != nil || !c.HideQueue {
		t.Fatalf("hide: %v, hidden %v", err, c.HideQueue)
	}
	if err := applyNow(w, ShowQueue{Colony: c.ID, Show: true}); err != nil || c.HideQueue {
		t.Errorf("show: %v, hidden %v", err, c.HideQueue)
	}
	if applyNow(w, ShowQueue{Colony: 5}) == nil {
		t.Error("missing colony accepted")
	}
}

// QueueDays adds up the projects in order and leaves out what waits.
func TestQueueDays(t *testing.T) {
	w, c := bareColony(1e9)
	w.Classes = StartingClasses()[:1]
	c.Queue = []BuildItem{{Type: Refinery, Progress: 5000}, {Ship: true}, {Type: AutomatedMine}}
	rate := w.IndustryPoints(c)
	refinery, mine := w.ItemPoints(c.Body, &c.Queue[0])-5000, w.ItemPoints(c.Body, &c.Queue[2])
	got := w.QueueDays(c)
	if !near(got[0], refinery/rate) || !math.IsInf(got[1], 1) || !near(got[2], (refinery+mine)/rate) {
		t.Errorf("days %v", got)
	}
}
