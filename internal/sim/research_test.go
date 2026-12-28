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
	}
}

func TestFocusShares(t *testing.T) {
	var r Research
	for f := range NumFields {
		if !near(r.Share(f), 1./6) {
			t.Errorf("no focus: %v share %g, want 1/6", f, r.Share(f))
		}
	}
	r.Focus = new(Military)
	sum := 0.0
	for f := range NumFields {
		want := 1. / 12
		if f == Military {
			want = 1. / 3
		}
		if !near(r.Share(f), want) {
			t.Errorf("focus on military: %v share %g, want %g", f, r.Share(f), want)
		}
		sum += r.Share(f)
	}
	if !near(sum, 0.75) {
		t.Errorf("focus leaves %g of all points, want 0.75", sum)
	}
}

func TestResearchAccumulates(t *testing.T) {
	w, c := bareColony(1e9)
	w.Research.Focus = new(Physics)
	w.researchStep()
	made := w.ResearchPoints(c)
	if got, want := w.Research.Points[Physics], made/3; made <= 0 || !near(got, want) {
		t.Errorf("physics points %g, want %g", got, want)
	}
	if got, want := w.Research.Points[Society], made/12; !near(got, want) {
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
		want := 25
		if f == Engineering || f == Society {
			want++ // the one known from the start came later
		}
		if len(line) != want || !slices.Contains(StartingTechs, line[0]) || slices.ContainsFunc(line[1:], func(id TechID) bool { return slices.Contains(StartingTechs, id) }) {
			t.Errorf("%v line has %d technologies, want %d, the first one known from the start", f, len(line), want)
		}
		for _, id := range line {
			if seen[id] || Techs[id].Field != f {
				t.Errorf("%v line: %s twice, or from another field", f, Techs[id].Name)
			}
			seen[id] = true
		}
	}
	if len(seen) != int(NumTechs) {
		t.Errorf("lines hold %d technologies, want %d", len(seen), NumTechs)
	}
}

func TestCoreNeverMissed(t *testing.T) {
	for seed := range uint64(20) {
		for f := range NumFields {
			order := runBreakthroughs(seed, LuckHarsh, f, len(Lines[f]))
			for _, id := range Lines[f] {
				if Techs[id].Core && !slices.Contains(order, id) {
					t.Errorf("seed %d: core %s missed", seed, Techs[id].Name)
				}
			}
		}
	}
}

func TestUnlockChance(t *testing.T) {
	var cores, nonCore []TechID
	for _, tech := range Techs {
		if tech.Core || slices.Contains(StartingTechs, tech.ID) {
			cores = append(cores, tech.ID)
		} else {
			nonCore = append(nonCore, tech.ID)
		}
	}
	tests := []struct {
		name                 string
		luck                 TechLuck
		cores, known, missed int // core or starting ones known, others known and missed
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

func TestNextFillsGaps(t *testing.T) {
	// A later tech known, an earlier one neither known nor missed, as after
	// forgetting: the earlier one is still ahead in the line.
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
		if w.FacilityAvailable(AutomatedMine) || w.Apply(AddBuildItem{Type: AutomatedMine}) == nil {
			t.Fatal("automated mine available before automated mining")
		}
		w.learn(TechAutomatedMining)
		if !w.FacilityAvailable(AutomatedMine) || w.Apply(AddBuildItem{Type: AutomatedMine}) != nil {
			t.Error("automated mine not available after automated mining")
		}
		if !w.FacilityAvailable(Shipyard) {
			t.Error("shipyard locked although it needs no technology")
		}
	})
	t.Run("modify", func(t *testing.T) {
		made := func(learn bool) float64 {
			w, c := bareColony(1e9)
			if learn {
				w.learn(TechSuperconductors)
			}
			return w.IndustryPoints(c)
		}
		if before, after := made(false), made(true); !near(after, before*1.15) {
			t.Errorf("industry %g before, %g after, want +15%%", before, after)
		}
	})
	for _, k := range []struct {
		kind EffectKind
		tech TechID
		name string
	}{
		{UnlockComponent, TechFusionDrive, "fusion drive"},
		{UnlockPolicy, TechLongevity, "longevity treatments"},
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
	for _, tt := range []struct {
		name    string
		people  int64
		failing bool
		want    *Field
	}{
		{"needs met", 1e9, false, nil},
		{"small colony failing", 1e6 - 1, true, nil},
		{"large colony failing", 1e6, true, new(Biology)},
	} {
		world := func(mode AutoMode) *World {
			w, c := bareColony(tt.people)
			c.Failing = tt.failing
			w.Research.Focus, w.Research.Auto = new(Society), mode
			w.automateResearch()
			return w
		}
		if w := world(Manual); !w.Research.InFocus(Society) {
			t.Errorf("%s: manual changed the focus", tt.name)
		} else if _, ok := w.ProposedFocus(); ok {
			t.Errorf("%s: manual proposes a focus", tt.name)
		}
		w := world(Advised)
		f, ok := w.ProposedFocus()
		if !ok || !w.Research.InFocus(Society) || !sameFocus(f, tt.want) {
			t.Errorf("%s: advised proposes %v, %v", tt.name, f, ok)
		}
		w.Apply(AcceptResearchProposal{})
		if _, ok := w.ProposedFocus(); ok || !sameFocus(w.Research.Focus, tt.want) {
			t.Errorf("%s: accepted proposal not in effect", tt.name)
		}
		if w := world(Automatic); !sameFocus(w.Research.Focus, tt.want) {
			t.Errorf("%s: wrong automatic focus", tt.name)
		}
	}
}

func sameFocus(a, b *Field) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

func TestResearchCommands(t *testing.T) {
	var w World
	r := &w.Research
	if err := w.Apply(SetFocus{Field: Biology, On: true}); err != nil || !r.InFocus(Biology) || r.Auto != Manual {
		t.Errorf("SetFocus: %v, automation %v", err, r.Auto)
	}
	w.Apply(SetFocus{Field: Physics, On: true})
	if !r.InFocus(Physics) || r.InFocus(Biology) {
		t.Error("a new focus does not replace the old one")
	}
	w.Apply(SetFocus{Field: Biology})
	if !r.InFocus(Physics) {
		t.Error("taking biology out of focus changed the focus on physics")
	}
	w.Apply(SetFocus{Field: Physics})
	if r.Focus != nil {
		t.Error("focus not taken out")
	}
	for _, bad := range []Command{SetFocus{Field: NumFields, On: true}, SetResearchMode{Mode: 9}} {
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
	// The three before the warp drive may be missed.
	if n := len(order); n < 2 || order[n-2] != TechWarpDrive || order[n-1] != TechGasGiantHarvesting {
		t.Errorf("first five Physics breakthroughs: %v", order)
	}
}

func TestStartingTechs(t *testing.T) {
	w := testWorld()
	r := &w.Research
	for id := range NumTechs {
		if start := slices.Contains(StartingTechs, id); r.Known[id] != start || start && Techs[id].Core {
			t.Errorf("%s: known %v, core %v", Techs[id].Name, r.Known[id], Techs[id].Core)
		}
	}
	if r.Breakthroughs != [NumFields]int{} {
		t.Errorf("starting technologies counted as breakthroughs: %v", r.Breakthroughs)
	}
	for _, e := range w.Events {
		if e.Kind == EventBreakthrough {
			t.Errorf("breakthrough event at start: %s", e.Text)
		}
	}
	for t2, want := range map[FacilityType]bool{Shipyard: true, Refinery: true, Fortifications: true, Relay: true, AutomatedMine: false} {
		if w.FacilityAvailable(t2) != want {
			t.Errorf("%v available at the start: %v", t2, !want)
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
