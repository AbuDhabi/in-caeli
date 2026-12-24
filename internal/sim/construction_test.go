package sim

import (
	"slices"
	"testing"
)

func TestCommands(t *testing.T) {
	queue := func(c *Colony) []FacilityType {
		var ts []FacilityType
		for _, it := range c.Queue {
			ts = append(ts, it.Type)
		}
		return ts
	}
	tests := []struct {
		name    string
		cmds    []Command
		want    []FacilityType
		wantErr bool // of the last command
	}{
		{"add", []Command{AddBuildItem{Type: AutomatedMine}}, []FacilityType{AutomatedMine}, false},
		{"second of a single one", []Command{AddBuildItem{Type: Shipyard}, AddBuildItem{Type: Shipyard}}, []FacilityType{Shipyard}, true},
		{"unknown facility", []Command{AddBuildItem{Type: NumFacilityTypes}}, nil, true},
		{"locked by technology", []Command{AddBuildItem{Type: Defense}}, nil, true},
		{"unknown colony", []Command{AddBuildItem{Colony: 5, Type: Shipyard}}, nil, true},
		{"remove", []Command{AddBuildItem{Type: Shipyard}, AddBuildItem{Type: AutomatedMine}, RemoveBuildItem{Index: 0}}, []FacilityType{AutomatedMine}, false},
		{"remove out of range", []Command{AddBuildItem{Type: Shipyard}, RemoveBuildItem{Index: 1}}, []FacilityType{Shipyard}, true},
		{"move to front", []Command{AddBuildItem{Type: Shipyard}, AddBuildItem{Type: AutomatedMine}, AddBuildItem{Type: AdminCenter},
			MoveBuildItem{From: 2, To: 0}}, []FacilityType{AdminCenter, Shipyard, AutomatedMine}, false},
		{"move to back", []Command{AddBuildItem{Type: Shipyard}, AddBuildItem{Type: AutomatedMine}, AddBuildItem{Type: AdminCenter},
			MoveBuildItem{From: 0, To: 2}}, []FacilityType{AutomatedMine, AdminCenter, Shipyard}, false},
		{"move out of range", []Command{AddBuildItem{Type: Shipyard}, MoveBuildItem{From: 0, To: 1}}, []FacilityType{Shipyard}, true},
	}
	for _, tt := range tests {
		w, c := bareColony(1e9)
		w.learn(TechOrbitalAssembly)
		w.learn(TechAutomatedMining)
		w.learn(TechPlanetaryAdministration)
		var err error
		for _, cmd := range tt.cmds {
			err = w.Apply(cmd)
		}
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: error %v, want error %v", tt.name, err, tt.wantErr)
		}
		got := queue(c)
		if len(got) != len(tt.want) {
			t.Errorf("%s: queue %v, want %v", tt.name, got, tt.want)
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("%s: queue %v, want %v", tt.name, got, tt.want)
				break
			}
		}
	}
}

// TestBuild checks how the industry points of a day are spent: ships first,
// what is left goes on to the next project, and the rest is lost.
func TestBuild(t *testing.T) {
	w, c := bareColony(1e9, Facility{Type: Shipyard, Count: 1})
	w.Classes = []ShipClass{{Name: "Hull", Parts: []Part{{CompHull, 1}}}}
	day := w.BuildPoints(c)
	ship := w.Classes[0].Stats().Points
	c.ShipQueue = []ShipOrder{{Progress: ship - day/2}}
	c.Queue = []BuildItem{{Type: RelayStation, Progress: w.FacilityPoints(RelayStation) - day/4}, {Type: Defense}}
	w.build(c)
	if len(w.Ships) != 1 || len(c.ShipQueue) != 0 || c.Count(RelayStation) != 1 || len(c.Queue) != 1 || !near(c.Queue[0].Progress, day/4) {
		t.Errorf("%d ships, queue %v and %v, want the last at %g", len(w.Ships), c.ShipQueue, c.Queue, day/4)
	}

	// A blockade holds up ships, not facilities.
	c.ShipQueue, c.Blockaded = []ShipOrder{{}}, true
	w.build(c)
	if c.ShipQueue[0].Progress != 0 || !near(c.Queue[0].Progress, day*5/4) {
		t.Errorf("blockaded: ship at %g, defense at %g", c.ShipQueue[0].Progress, c.Queue[0].Progress)
	}

	// Technologies: cheaper facilities, faster ships.
	price, days := w.FacilityPoints(Defense), w.ShipBuildDays(c, &ClassStats{Points: 1000})
	w.learn(TechModularConstruction)
	w.learn(TechOrbitalPrinting)
	if got := w.FacilityPoints(Defense); !near(got, 0.8*price) {
		t.Errorf("modular construction: %g points, want %g", got, 0.8*price)
	}
	if got := w.ShipBuildDays(c, &ClassStats{Points: 1000}); !near(got, days/1.5) {
		t.Errorf("printed in orbit: %g days, want %g", got, days/1.5)
	}
}

func TestAutomationModes(t *testing.T) {
	for _, mode := range []AutoMode{Manual, Advised, Automatic} {
		w := testWorld()
		c := &w.Colonies[0]
		c.Construction = mode
		w.learn(TechAutomatedMining)
		for range 30 * 24 {
			w.Tick()
		}
		switch mode {
		case Manual:
			if len(c.Queue) != 0 || len(c.Proposals) != 0 {
				t.Errorf("manual: queue %d, proposals %d", len(c.Queue), len(c.Proposals))
			}
		case Advised:
			if len(c.Queue) != 0 || len(c.Proposals) == 0 {
				t.Errorf("advised: queue %d, proposals %d", len(c.Queue), len(c.Proposals))
			}
			if err := w.Apply(AcceptProposal{Index: 0}); err != nil || len(c.Queue) != 1 {
				t.Errorf("accept: %v, queue %d", err, len(c.Queue))
			}
		case Automatic:
			if len(c.Queue) == 0 && len(c.Facilities) == len(homeFacilities) {
				t.Error("automatic: nothing queued or built")
			}
		}
	}
}

// TestAutomationOrder checks what construction automation builds, in turn.
func TestAutomationOrder(t *testing.T) {
	w := testWorld()
	w.learn(TechAutomatedMining)
	w.learn(TechKineticInterceptors) // unlocks defenses
	c := &w.Colonies[0]
	c.Facilities = nil
	var built []FacilityType
	for range 8 {
		w.automate(c)
		if len(c.Queue) == 0 {
			break
		}
		built = append(built, c.Queue[0].Type)
		c.addFacilities(c.Queue[0].Type, 1)
		c.Queue = nil
	}
	want := []FacilityType{AutomatedMine}
	if w.FacilityAvailable(Shipyard) {
		want = append(want, Shipyard)
	}
	for range int(policingMax / policingPer) {
		want = append(want, Defense)
	}
	if !slices.Equal(built, want) {
		t.Errorf("built %v, want %v", built, want)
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
