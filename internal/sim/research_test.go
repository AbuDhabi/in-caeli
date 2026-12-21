package sim

import (
	"fmt"
	"slices"
	"testing"
)

func TestTechTable(t *testing.T) {
	names := map[string]bool{}
	for i, tech := range Techs {
		if tech.ID != TechID(i) {
			t.Errorf("%s: ID %d at index %d", tech.Name, tech.ID, i)
		}
		if tech.Name == "" || names[tech.Name] || tech.Text == "" || len(tech.Effects) == 0 {
			t.Errorf("tech %d: missing or duplicate name, text or effects", i)
		}
		names[tech.Name] = true
		if !slices.Contains(SubAreas[tech.Field], tech.SubArea) {
			t.Errorf("%s: sub-area %q not in %v", tech.Name, tech.SubArea, tech.Field)
		}
		for _, p := range tech.Requires {
			if p < 0 || p >= NumTechs || p == tech.ID {
				t.Errorf("%s: bad prerequisite %d", tech.Name, p)
				continue
			}
			if tech.Core && !Techs[p].Core {
				t.Errorf("core %s requires non-core %s", tech.Name, Techs[p].Name)
			}
		}
	}
	// No cycles: every technology is reachable by learning in table order
	// repeatedly from nothing.
	var known [NumTechs]bool
	for changed := true; changed; {
		changed = false
		for _, tech := range Techs {
			if known[tech.ID] {
				continue
			}
			ok := true
			for _, p := range tech.Requires {
				ok = ok && known[p]
			}
			if ok {
				known[tech.ID], changed = true, true
			}
		}
	}
	for i, k := range known {
		if !k {
			t.Errorf("%s is unreachable (prerequisite cycle)", Techs[i].Name)
		}
	}
	if !slices.Contains(Techs[TechWarpDrive].Requires, TechEntanglementRelay) {
		t.Error("FTL travel does not require FTL communication")
	}
	for f := range NumFields {
		core := 0
		for _, tech := range Techs {
			if tech.Field == f && tech.Core {
				core++
			}
		}
		if core < 3 || core > 6 {
			t.Errorf("%v has %d core technologies, want 3 to 6", f, core)
		}
	}
}

func TestFocusShares(t *testing.T) {
	tests := []struct {
		name  string
		focus [NumFields]float64
		want  [NumFields]float64
	}{
		{"zero splits evenly", [NumFields]float64{}, [NumFields]float64{1. / 6, 1. / 6, 1. / 6, 1. / 6, 1. / 6, 1. / 6}},
		{"proportional", [NumFields]float64{Physics: 6, Biology: 2}, [NumFields]float64{Physics: 0.75, Biology: 0.25}},
		{"one field", [NumFields]float64{Military: 10}, [NumFields]float64{Military: 1}},
	}
	for _, tt := range tests {
		got := focusShares(tt.focus)
		for f := range NumFields {
			if !near(got[f], tt.want[f]) && !(got[f] == 0 && tt.want[f] == 0) {
				t.Errorf("%s: %v share %g, want %g", tt.name, f, got[f], tt.want[f])
			}
		}
	}
}

func TestResearchAccumulates(t *testing.T) {
	w, c := bareColony(1e9, Facility{Type: ResearchLab, Count: 10}, Facility{Type: NuclearPlant, Count: 1})
	w.Research.Focus[Physics] = 3
	w.Research.Focus[Society] = 1
	w.produce(c)
	w.researchStep()
	if got, want := w.Research.Points[Physics], 10*LabPoints*0.75; !near(got, want) {
		t.Errorf("physics points %g, want %g", got, want)
	}
	if got, want := w.Research.Points[Society], 10*LabPoints*0.25; !near(got, want) {
		t.Errorf("society points %g, want %g", got, want)
	}
}

// runBreakthroughs makes n breakthroughs in f and returns the order of learned techs.
func runBreakthroughs(seed uint64, luck TechLuck, f Field, n int) []TechID {
	w := &World{Seed: seed}
	w.Research.Luck = luck
	w.updateEligible()
	var order []TechID
	for range n {
		w.Time += 30 * Day
		before := w.Research.Known
		w.Research.Points[f] = w.Research.Threshold(f)
		if !w.breakthrough(f) {
			break
		}
		for id := range NumTechs {
			if w.Research.Known[id] && !before[id] {
				order = append(order, id)
			}
		}
	}
	return order
}

func TestCoreFirst(t *testing.T) {
	for seed := range uint64(20) {
		order := runBreakthroughs(seed, LuckHarsh, Physics, 3)
		// Relay (ID 0) and reactor are core and eligible from the start;
		// metric engineering and the fusion drive become eligible next.
		want := []TechID{TechEntanglementRelay, TechFusionReactor, TechFusionDrive}
		if !slices.Equal(order, want) {
			t.Fatalf("seed %d: first breakthroughs %v, want %v", seed, order, want)
		}
	}
}

func TestHarshLuckVaries(t *testing.T) {
	orders := map[string]bool{}
	for seed := range uint64(10) {
		orders[fmt.Sprint(runBreakthroughs(seed, LuckHarsh, Engineering, 10))] = true
	}
	if len(orders) < 3 {
		t.Errorf("only %d different orders over 10 seeds", len(orders))
	}
}

func TestEveryTechDrawn(t *testing.T) {
	for _, luck := range []TechLuck{LuckNormal, LuckKind, LuckHarsh} {
		for f := range NumFields {
			n := 0
			for _, tech := range Techs {
				if tech.Field == f {
					n++
				}
			}
			// Techs with prerequisites in other fields need those first.
			w := &World{Seed: 1}
			w.Research.Luck = luck
			for _, tech := range Techs {
				if tech.Field != f {
					w.learn(tech.ID)
				}
			}
			for range n {
				w.Time += Month
				w.Research.Points[f] = w.Research.Threshold(f)
				w.breakthrough(f)
			}
			for _, tech := range Techs {
				if tech.Field == f && !w.Research.Known[tech.ID] {
					t.Errorf("luck %d: %s never drawn", luck, tech.Name)
				}
			}
		}
	}
}

func TestThresholdGrows(t *testing.T) {
	var r Research
	r.Breakthroughs[Physics] = 2
	if got := r.Threshold(Physics); !near(got, BaseThreshold*1.15*1.15) {
		t.Errorf("threshold %g", got)
	}
}

func TestEffects(t *testing.T) {
	t.Run("unlock facility", func(t *testing.T) {
		w := testWorld()
		if w.FacilityAvailable(HabitatModule) || w.Apply(AddBuildItem{Type: HabitatModule}) == nil {
			t.Fatal("habitat module available before closed-loop life support")
		}
		w.learn(TechLifeSupport)
		if !w.FacilityAvailable(HabitatModule) || w.Apply(AddBuildItem{Type: HabitatModule}) != nil {
			t.Error("habitat module not available after closed-loop life support")
		}
		if !w.FacilityAvailable(Shipyard) {
			t.Error("shipyard locked although orbital assembly is a starting technology")
		}
		if !w.FacilityAvailable(Farm) {
			t.Error("farm locked")
		}
	})
	t.Run("modify", func(t *testing.T) {
		mined := func(learn bool) float64 {
			w, c := bareColony(1e9, Facility{Type: Mine, Product: Metals, Count: 1}, Facility{Type: NuclearPlant, Count: 1})
			if learn {
				w.learn(TechAutomatedMining)
			}
			w.produce(c)
			return c.Stock[Metals]
		}
		if before, after := mined(false), mined(true); !near(after, before*1.2) {
			t.Errorf("mining %g before, %g after, want +20%%", before, after)
		}
		power := func(learn bool) float64 {
			w, c := bareColony(1e9, Facility{Type: NuclearPlant, Count: 1})
			if learn {
				w.learn(TechFusionReactor)
			}
			w.produce(c)
			return c.PowerSupply
		}
		if before, after := power(false), power(true); !near(after, before*1.25) {
			t.Errorf("power %g before, %g after, want +25%%", before, after)
		}
	})
	for _, k := range []struct {
		kind EffectKind
		tech TechID
		name string
	}{
		{UnlockComponent, TechFusionDrive, "fusion drive"},
		{UnlockPolicy, TechGeneTherapy, "public gene therapy"},
		{UnlockAction, TechEntanglementRelay, "FTL communication"},
	} {
		w := &World{}
		if slices.Contains(w.Unlocked(k.kind), k.name) {
			t.Errorf("%s unlocked before %s", k.name, Techs[k.tech].Name)
		}
		w.learn(k.tech)
		if !slices.Contains(w.Unlocked(k.kind), k.name) {
			t.Errorf("%s not unlocked by %s", k.name, Techs[k.tech].Name)
		}
	}
}

func TestBreakthroughEvent(t *testing.T) {
	w := &World{}
	w.learn(TechFusionReactor)
	if len(w.Events) != 1 || w.Events[0].Kind != EventBreakthrough {
		t.Errorf("events %+v", w.Events)
	}
}

func TestResearchAutomation(t *testing.T) {
	policy := [NumFields]float64{Physics: 8, Engineering: 4, Biology: 1}
	for _, mode := range []AutoMode{Manual, Advised, Automatic} {
		w, c := bareColony(1e9)
		w.Research.Focus = [NumFields]float64{Society: 7}
		w.Research.Auto = ResearchAutomation{Mode: mode, Policy: policy}
		c.Short[Food] = true
		w.automateResearch()
		want := policy
		want[Biology] += automationBoost // the famine raises biology
		switch mode {
		case Manual:
			if w.Research.Focus != ([NumFields]float64{Society: 7}) {
				t.Errorf("manual changed focus to %v", w.Research.Focus)
			}
		case Advised:
			if w.Research.Focus != ([NumFields]float64{Society: 7}) || w.Research.Auto.Proposal != want {
				t.Errorf("advised: focus %v, proposal %v", w.Research.Focus, w.Research.Auto.Proposal)
			}
			w.Apply(AcceptResearchProposal{})
			if w.Research.Focus != want {
				t.Errorf("accepted proposal gives %v", w.Research.Focus)
			}
		case Automatic:
			if w.Research.Focus != want {
				t.Errorf("automatic focus %v, want %v", w.Research.Focus, want)
			}
		}
	}
}

func TestResearchCommands(t *testing.T) {
	var w World
	if err := w.Apply(SetFocus{Field: Biology, Weight: 4}); err != nil || w.Research.Focus[Biology] != 4 {
		t.Errorf("SetFocus: %v", err)
	}
	for _, bad := range []Command{SetFocus{Field: NumFields}, SetFocus{Weight: 11}, SetFocus{Weight: -1},
		SetResearchMode{Mode: 9}, SetResearchPolicy{Weight: 20}} {
		if w.Apply(bad) == nil {
			t.Errorf("%#v accepted", bad)
		}
	}
}

func TestResearchDeterministic(t *testing.T) {
	run := func() [NumTechs]bool {
		w := testWorld()
		w.Seed = 3
		for range 5 * 360 * 24 {
			w.Tick()
		}
		return w.Research.Known
	}
	a, b := run(), run()
	if a != b {
		t.Error("same seed learned different technologies")
	}
	n := 0
	for _, k := range a {
		if k {
			n++
		}
	}
	if n < 6 {
		t.Errorf("only %d technologies after 5 years", n)
	}
}

func TestHelium3AfterWarp(t *testing.T) {
	w := testWorld()
	var order []TechID
	for range 6 {
		w.Research.Points[Physics] = w.Research.Threshold(Physics)
		w.updateEligible()
		before := w.Research.Known
		w.breakthrough(Physics)
		for i := range Techs {
			if w.Research.Known[i] && !before[i] {
				order = append(order, TechID(i))
			}
		}
	}
	if len(order) != 6 || order[4] != TechWarpDrive || order[5] != TechGasGiantHarvesting {
		t.Errorf("first six Physics breakthroughs: %v", order)
	}
}

func TestStartingTechs(t *testing.T) {
	w := testWorld()
	r := &w.Research
	if !r.Known[TechOrbitalAssembly] || !w.FacilityAvailable(Shipyard) {
		t.Error("orbital assembly not known at start")
	}
	if r.Breakthroughs[Engineering] != 0 {
		t.Errorf("starting technology counted as %d breakthroughs", r.Breakthroughs[Engineering])
	}
	for _, e := range w.Events {
		if e.Kind == EventBreakthrough {
			t.Errorf("breakthrough event at start: %s", e.Text)
		}
	}
}
