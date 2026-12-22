package sim

import (
	"math/rand/v2"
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
	var order []TechID
	for range n {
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

func TestLines(t *testing.T) {
	seen := map[TechID]bool{}
	for f := range NumFields {
		line := Lines[f]
		if len(line) != 25 {
			t.Errorf("%v line has %d technologies, want 25", f, len(line))
		}
		pos := map[TechID]int{}
		for i, id := range line {
			if seen[id] || Techs[id].Field != f {
				t.Errorf("%v line: %s twice, or from another field", f, Techs[id].Name)
			}
			seen[id], pos[id] = true, i
			if i > 0 && Techs[id].Core && !Techs[line[i-1]].Core {
				t.Errorf("%v line: core %s after a non-core technology", f, Techs[id].Name)
			}
		}
		for _, id := range line {
			for _, p := range Techs[id].Requires {
				if Techs[p].Field == f && pos[p] > pos[id] {
					t.Errorf("%s comes before its prerequisite %s", Techs[id].Name, Techs[p].Name)
				}
			}
		}
	}
	if len(seen) != int(NumTechs) {
		t.Errorf("lines hold %d technologies, want %d", len(seen), NumTechs)
	}
}

func TestCoreFirst(t *testing.T) {
	for seed := range uint64(20) {
		order := runBreakthroughs(seed, LuckHarsh, Physics, 6)
		want := Lines[Physics][:6]
		if !slices.Equal(order, want) {
			t.Fatalf("seed %d: first breakthroughs %v, want %v", seed, order, want)
		}
	}
}

func TestUnlockChance(t *testing.T) {
	var cores, nonCore []TechID
	for _, tech := range Techs {
		if tech.Core {
			cores = append(cores, tech.ID)
		} else {
			nonCore = append(nonCore, tech.ID)
		}
	}
	tests := []struct {
		name                 string
		luck                 TechLuck
		cores, known, missed int // cores known, non-core known and missed
		want                 float64
	}{
		{"start", LuckNormal, 3, 0, 0, 0.5},
		{"harsh", LuckHarsh, 3, 3, 0, 0.35},
		{"kind", LuckKind, 3, 3, 0, 0.65},
		{"all", LuckAll, 3, 3, 0, 1},
		{"one miss beyond", LuckNormal, 10, 2, 3, 0.75},
		{"more unlocks than misses", LuckNormal, 10, 5, 2, 0.5},
		{"capped", LuckHarsh, 10, 3, 3 + 3, 1},
		{"half would be lost", LuckNormal, 1, 0, 1, 1},
	}
	for _, tt := range tests {
		var r Research
		r.Luck = tt.luck
		for _, id := range cores[:tt.cores] {
			r.Known[id] = true
		}
		for _, id := range nonCore[:tt.known] {
			r.Known[id] = true
		}
		for _, id := range nonCore[tt.known : tt.known+tt.missed] {
			r.Missed[id] = true
		}
		if got := r.UnlockChance(); !near(got, tt.want) {
			t.Errorf("%s: chance %g, want %g", tt.name, got, tt.want)
		}
	}
}

// researchAll makes breakthroughs in fields picked by a seeded draw until
// every line is done, checking after each that no fewer technologies are
// known than missed. It returns the research state.
func researchAll(t *testing.T, seed uint64, luck TechLuck) Research {
	w := &World{Seed: seed}
	w.Research.Luck = luck
	fields := rand.New(rand.NewPCG(seed, 1))
	for done := 0; done < int(NumFields); {
		done = 0
		for f := range NumFields {
			if _, ok := w.Research.next(f); !ok {
				done++
			}
		}
		f := Field(fields.IntN(int(NumFields)))
		w.Research.Points[f] = w.Research.Threshold(f)
		w.breakthrough(f)
		known, missed := 0, 0
		for id := range NumTechs {
			if w.Research.Known[id] {
				known++
			}
			if w.Research.Missed[id] {
				missed++
			}
		}
		if missed > known {
			t.Fatalf("seed %d luck %d: %d missed, only %d known", seed, luck, missed, known)
		}
	}
	return w.Research
}

func TestHalfGuaranteed(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	for _, luck := range []TechLuck{LuckHarsh, LuckNormal, LuckKind} {
		fewest, total := int(NumTechs), 0
		for seed := range uint64(300) {
			r := researchAll(t, seed, luck)
			known := 0
			for id := range NumTechs {
				if r.Known[id] == r.Missed[id] {
					t.Fatalf("seed %d: %s both or neither known and missed", seed, Techs[id].Name)
				}
				if r.Known[id] {
					known++
				}
			}
			fewest, total = min(fewest, known), total+known
		}
		t.Logf("luck %d: %d to %.1f known on average, of %d", luck, fewest, float64(total)/300, NumTechs)
		if 2*fewest < int(NumTechs) {
			t.Errorf("luck %d: only %d of %d technologies known", luck, fewest, NumTechs)
		}
		if fewest == int(NumTechs) {
			t.Errorf("luck %d: nothing ever missed", luck)
		}
	}
}

func TestMissesDeterministic(t *testing.T) {
	a, b := researchAll(t, 7, LuckNormal), researchAll(t, 7, LuckNormal)
	if a.Known != b.Known || a.Missed != b.Missed {
		t.Error("same seed missed different technologies")
	}
	outcomes := map[[NumTechs]bool]bool{}
	for seed := range uint64(10) {
		outcomes[researchAll(t, seed, LuckNormal).Missed] = true
	}
	if len(outcomes) < 5 {
		t.Errorf("only %d different outcomes over 10 seeds", len(outcomes))
	}
}

func TestOldSaveRollsGaps(t *testing.T) {
	// A save from before missable technologies: a later tech known, an
	// earlier one not. The earlier one is still ahead in the line.
	w := &World{Seed: 1}
	for _, id := range Lines[Physics][:6] {
		w.Research.Known[id] = true
	}
	w.Research.Known[TechAntimatterCatalysis] = true
	if id, _ := w.Research.next(Physics); id != TechSurveyTelescopes {
		t.Errorf("next in line %s, want %s", Techs[id].Name, Techs[TechSurveyTelescopes].Name)
	}
}

func TestThresholdGrows(t *testing.T) {
	var r Research
	r.Breakthroughs[Physics] = 2
	if got := r.Threshold(Physics); !near(got, BaseThreshold*ThresholdGrowth*ThresholdGrowth) {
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
		for range 15 * 360 * 24 {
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
		t.Errorf("only %d technologies after 15 years", n)
	}
}

func TestHelium3AfterWarp(t *testing.T) {
	w := testWorld()
	var order []TechID
	for range 5 {
		w.Research.Points[Physics] = w.Research.Threshold(Physics)
		before := w.Research.Known
		w.breakthrough(Physics)
		for i := range Techs {
			if w.Research.Known[i] && !before[i] {
				order = append(order, TechID(i))
			}
		}
	}
	if len(order) != 5 || order[3] != TechWarpDrive || order[4] != TechGasGiantHarvesting {
		t.Errorf("first five Physics breakthroughs: %v", order)
	}
}

func TestStartingTechs(t *testing.T) {
	w := testWorld()
	r := &w.Research
	if !r.Known[TechOrbitalAssembly] || !w.FacilityAvailable(Shipyard) {
		t.Error("orbital assembly not known at start")
	}
	for f := range NumFields {
		if id := Lines[f][0]; !r.Known[id] || !slices.Contains(StartingTechs, id) {
			t.Errorf("%v: first core technology %s not known at start", f, Techs[id].Name)
		}
		if r.Breakthroughs[f] != 0 {
			t.Errorf("%v: starting technology counted as %d breakthroughs", f, r.Breakthroughs[f])
		}
	}
	if len(StartingTechs) != int(NumFields) {
		t.Errorf("%d starting technologies, want one per field", len(StartingTechs))
	}
	for _, e := range w.Events {
		if e.Kind == EventBreakthrough {
			t.Errorf("breakthrough event at start: %s", e.Text)
		}
	}
}

func TestForgottenRelearned(t *testing.T) {
	for seed := range uint64(20) {
		w := &World{Seed: seed}
		w.Research.Luck = LuckHarsh
		for _, id := range Lines[Physics][:21] {
			w.learn(id)
		}
		w.forget(TechAntimatterCatalysis)
		w.Research.Points[Physics] = w.Research.Threshold(Physics)
		w.breakthrough(Physics)
		if !w.Research.Known[TechAntimatterCatalysis] || w.Research.Forgotten[TechAntimatterCatalysis] {
			t.Fatalf("seed %d: forgotten technology not relearned", seed)
		}
	}
}
