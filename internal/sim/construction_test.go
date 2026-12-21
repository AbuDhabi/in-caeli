package sim

import (
	"math"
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
		{"add", []Command{AddBuildItem{Type: Farm, Product: Food}}, []FacilityType{Farm}, false},
		{"add product-less", []Command{AddBuildItem{Type: School}}, []FacilityType{School}, false},
		{"unknown facility", []Command{AddBuildItem{Type: NumFacilityTypes}}, nil, true},
		{"bad product", []Command{AddBuildItem{Type: Farm, Product: Metals}}, nil, true},
		{"locked by technology", []Command{AddBuildItem{Type: Defense}}, nil, true},
		{"unknown colony", []Command{AddBuildItem{Colony: 5, Type: School}}, nil, true},
		{"remove", []Command{AddBuildItem{Type: School}, AddBuildItem{Type: Farm, Product: Food}, RemoveBuildItem{Index: 0}}, []FacilityType{Farm}, false},
		{"remove out of range", []Command{AddBuildItem{Type: School}, RemoveBuildItem{Index: 1}}, []FacilityType{School}, true},
		{"move to front", []Command{AddBuildItem{Type: School}, AddBuildItem{Type: Farm, Product: Food}, AddBuildItem{Type: ConstructionYard},
			MoveBuildItem{From: 2, To: 0}}, []FacilityType{ConstructionYard, School, Farm}, false},
		{"move to back", []Command{AddBuildItem{Type: School}, AddBuildItem{Type: Farm, Product: Food}, AddBuildItem{Type: ConstructionYard},
			MoveBuildItem{From: 0, To: 2}}, []FacilityType{Farm, ConstructionYard, School}, false},
		{"move out of range", []Command{AddBuildItem{Type: School}, MoveBuildItem{From: 0, To: 1}}, []FacilityType{School}, true},
	}
	for _, tt := range tests {
		w, c := bareColony(1e9)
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

func TestConstructionTime(t *testing.T) {
	farm := Facilities[Farm].Work // yard-days
	tests := []struct {
		name  string
		yards int
		farms int
		want  int // days until every farm is built
	}{
		{"one yard", 1, 1, int(math.Ceil(farm))},
		{"four yards on one farm build twice as fast", 4, 1, int(math.Ceil(farm / 2))},
		{"two yards build two farms side by side", 2, 2, int(math.Ceil(farm))},
		{"two yards, three farms: the third waits, then gets both", 2, 3, int(math.Ceil(farm)) + int(math.Ceil(farm/math.Sqrt2))},
		{"no yard: crews at a tenth", 0, 1, int(math.Ceil(farm / BaseCrew))},
	}
	for _, tt := range tests {
		w, c := bareColony(1e9, Facility{Type: ConstructionYard, Count: tt.yards}, Facility{Type: NuclearPlant, Count: 1})
		c.Stock.Add(Silicates, 1e7)
		c.Stock.Add(Alloys, 1e6)
		c.Stock.Add(Components, 1e6)
		c.Construction.Mode = Manual
		for range tt.farms {
			if err := w.Apply(AddBuildItem{Type: Farm, Product: Food}); err != nil {
				t.Fatal(err)
			}
		}
		day := 0
		for c.Count(Farm, Food) < tt.farms && day < 10*tt.want {
			day++
			w.produce(c)
			w.construct(c)
		}
		if day != tt.want {
			t.Errorf("%s: built after %d days, want %d", tt.name, day, tt.want)
		}
		if got := 1e6 - 100e3*float64(tt.farms); c.Stock[Alloys] != got {
			t.Errorf("%s: alloys left %g, want %g", tt.name, c.Stock[Alloys], got)
		}
	}
}

func TestYardSpeed(t *testing.T) {
	tests := []struct{ yards, want float64 }{
		{0, 0}, {0.5, 0.5}, {1, 1}, {4, 2}, {9, 3},
	}
	for _, tt := range tests {
		if got := yardSpeed(tt.yards); math.Abs(got-tt.want) > 1e-12 {
			t.Errorf("yardSpeed(%g) = %g, want %g", tt.yards, got, tt.want)
		}
	}
}

func TestConstructionWaitsForGoods(t *testing.T) {
	w, c := bareColony(1e9, Facility{Type: ConstructionYard, Count: 100}, Facility{Type: NuclearPlant, Count: 10})
	c.Stock.Add(Silicates, 500e3) // enough for a school, not a farm
	c.Stock.Add(Components, 200e3)
	w.Apply(AddBuildItem{Type: Farm, Product: Food})
	w.Apply(AddBuildItem{Type: School})
	// All 100 yards join the school: ten times one yard's speed.
	for range int(math.Ceil(Facilities[School].Work / 10)) {
		w.produce(c)
		w.construct(c)
	}
	if c.Count(School, 0) != 1 || c.Count(Farm, Food) != 0 || len(c.Queue) != 1 || c.Queue[0].Paid {
		t.Errorf("school %d, farm %d, queue %+v", c.Count(School, 0), c.Count(Farm, Food), c.Queue)
	}
}

func TestAutomationModes(t *testing.T) {
	for _, mode := range []AutoMode{Manual, Advised, Automatic} {
		w := testWorld()
		c := &w.Colonies[0]
		c.Construction.Mode = mode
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

func TestAutomationPolicy(t *testing.T) {
	w := testWorld()
	w.learn(TechKineticInterceptors) // unlocks defenses
	c := &w.Colonies[0]
	for _, k := range []Category{CatIndustry, CatHousing, CatResearch, CatMilitary} {
		w.Apply(SetConstructionPriority{Category: k, Weight: 0})
	}
	w.Apply(SetConstructionPriority{Category: CatResearch, Weight: 3})
	w.Apply(SetConstructionPriority{Category: CatMilitary, Weight: 1})
	for range 760 * 24 { // labs take two years
		w.Tick()
	}
	b := c.Construction.Built
	if b[CatIndustry] != 0 || b[CatHousing] != 0 || b[CatResearch] == 0 {
		t.Fatalf("built by category: %v", b)
	}
	if r := float64(b[CatResearch]) / float64(b[CatMilitary]); r < 2 || r > 4 {
		t.Errorf("research/defense builds %d/%d, want about 3", b[CatResearch], b[CatMilitary])
	}
	if c.Count(ResearchLab, 0) <= 100 {
		t.Errorf("research labs %d, want more than the starting 100", c.Count(ResearchLab, 0))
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
	w.event(EventFamine, 0, false, "famine")
	if !w.PauseRequested {
		t.Error("urgent event did not pause")
	}
	w.PauseRequested = false
	w.AutoPause = map[EventKind]bool{EventFamine: false, EventConstructionDone: true}
	w.event(EventFamine, 0, false, "famine")
	if w.PauseRequested {
		t.Error("overridden urgent event paused")
	}
	w.event(EventConstructionDone, 0, false, "built")
	if !w.PauseRequested {
		t.Error("overridden info event did not pause")
	}
}

func TestShortageEventOnce(t *testing.T) {
	w, c := bareColony(1e9)
	for range 3 {
		w.produce(c) // no food at all
	}
	n := 0
	for _, e := range w.Events {
		if e.Kind == EventFamine {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d famine events over 3 days, want 1", n)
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

func TestShowConstruction(t *testing.T) {
	w, c := bareColony(1e6)
	if err := applyNow(w, ShowConstruction{Colony: c.ID}); err != nil || !c.HideConstruction {
		t.Fatalf("hide: %v, hidden %v", err, c.HideConstruction)
	}
	if err := applyNow(w, ShowConstruction{Colony: c.ID, Show: true}); err != nil || c.HideConstruction {
		t.Errorf("show: %v, hidden %v", err, c.HideConstruction)
	}
	if applyNow(w, ShowConstruction{Colony: 5}) == nil {
		t.Error("missing colony accepted")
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
