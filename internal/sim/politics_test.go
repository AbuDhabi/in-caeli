package sim

import "testing"

// politicsWorld is the test world with politics and nothing automated.
func politicsWorld() *World {
	w := solarWorld()
	w.startPolitics()
	w.Politics.Auto.Mode = Manual
	return w
}

func months(w *World, n int) {
	for range n {
		w.politicsStep()
	}
}

func TestSatisfactionFollowsDemand(t *testing.T) {
	type setup func(w *World)
	tests := []struct {
		k         FactionKind
		good, bad setup
	}{
		{Labor, func(w *World) {}, func(w *World) { w.Colonies[0].Pops[0].Needs[NeedFood] = 0 }},
		{Industrialists, func(w *World) {}, func(w *World) { w.Colonies[0].Short[Metals], w.Colonies[0].Short[Alloys] = true, true }},
		{MilitaryFaction, func(w *World) { w.Research.Focus = [NumFields]float64{Military: 10} }, func(w *World) { w.Research.Focus = [NumFields]float64{Society: 10} }},
		{Scientists, func(w *World) { w.Research.Focus = [NumFields]float64{Physics: 10} }, func(w *World) { w.Research.Focus = [NumFields]float64{Society: 10} }},
		{Clergy, func(w *World) { w.Research.Focus = [NumFields]float64{Society: 10} }, func(w *World) { w.Research.Focus = [NumFields]float64{Biology: 10} }},
	}
	for _, tt := range tests {
		good, bad := politicsWorld(), politicsWorld()
		good.Politics.Government.Leader.Traits = nil
		bad.Politics.Government.Leader.Traits = nil
		tt.good(good)
		tt.bad(bad)
		if g, b := good.SatisfactionTarget(tt.k), bad.SatisfactionTarget(tt.k); g <= b {
			t.Errorf("%v: target %g when demands are met, %g when not", tt.k, g, b)
		}
		months(good, 30)
		target := good.SatisfactionTarget(tt.k)
		if got := good.Politics.Factions[tt.k].Satisfaction; got < target-1 || got > target+1 {
			t.Errorf("%v: satisfaction %g after 30 months, target %g", tt.k, got, target)
		}
	}
}

func TestTraitsShiftSatisfaction(t *testing.T) {
	w := politicsWorld()
	w.Politics.Government.Leader.Traits = nil
	base := w.SatisfactionTarget(MilitaryFaction)
	w.Politics.Government.Leader.Traits = []Trait{Hawk}
	if got := w.SatisfactionTarget(MilitaryFaction); got != min(base+15, 100) {
		t.Errorf("hawk: military target %g, want %g", got, base+15)
	}
}

func TestFormPower(t *testing.T) {
	favored := map[GovForm]FactionKind{Oligarchy: Industrialists, Junta: MilitaryFaction, Monarchy: Clergy,
		Technocracy: Scientists, Theocracy: Clergy}
	w := politicsWorld()
	republic := make([]float64, NumFactionKinds)
	for k, f := range w.Politics.Factions {
		republic[k] = f.Power
	}
	for form, k := range favored {
		w.Politics.Government.Form = form
		w.updateFactionSizes()
		if got := w.Politics.Factions[k].Power; got <= republic[k] {
			t.Errorf("%v: %v power %g, not above the republic's %g", form, k, got, republic[k])
		}
		if !w.Politics.InCoalition(k) {
			t.Errorf("%v: %v not in the coalition", form, k)
		}
	}
}

func TestColonistsFaction(t *testing.T) {
	w := politicsWorld()
	if w.Politics.Factions[Colonists].Size != 0 {
		t.Error("colonists without colonies")
	}
	id := shipAtMars(w, 2, Stockpile{})
	applyNow(w, FoundColony{Ship: id})
	w.updateFactionSizes()
	sum := 0.0
	for _, f := range w.Politics.Factions {
		sum += f.Size
	}
	if w.Politics.Factions[Colonists].Size <= 0 || !near(sum, 1) {
		t.Errorf("colonists %g, sizes sum to %g", w.Politics.Factions[Colonists].Size, sum)
	}
}

func TestStabilityBreakdown(t *testing.T) {
	w := politicsWorld()
	c := &w.Colonies[0]
	sum := 0.0
	for _, p := range w.StabilityBreakdown(c) {
		sum += p.Value
	}
	if got := w.StabilityTarget(c); got != min(max(sum, 0), 100) {
		t.Errorf("target %g, breakdown sums to %g", got, sum)
	}
	c.Pops[0].Needs[NeedFood] = 0
	if w.StabilityTarget(c) >= sum {
		t.Error("famine does not lower stability")
	}
}

func TestUnrestStages(t *testing.T) {
	for _, tt := range []struct {
		stability float64
		want      UnrestStage
	}{{80, Calm}, {45, Strikes}, {30, Riots}, {15, Insurgency}, {5, SecessionStage}} {
		if got := stageFor(tt.stability); got != tt.want {
			t.Errorf("stability %g: %v, want %v", tt.stability, got, tt.want)
		}
	}
	made := func(u UnrestStage) float64 {
		w, c := bareColony(1e8, Facility{Type: Farm, Product: Food, Count: 1}, Facility{Type: PowerPlant, Count: 1})
		c.Unrest = u
		w.produce(c)
		return c.Produced[Food]
	}
	calm := made(Calm)
	for u := Strikes; u < NumUnrestStages; u++ {
		if got := made(u); !near(got, calm*unrestOutput[u]) {
			t.Errorf("%v: food %g, want %g", u, got, calm*unrestOutput[u])
		}
	}
	w := politicsWorld()
	c := &w.Colonies[0]
	before := c.Count(Farm, Food)
	c.Unrest = Riots
	c.riotDamage(w)
	if c.Count(Farm, Food) != before-1 {
		t.Error("riots did not destroy the most numerous facility")
	}
}

func TestInfluenceIncome(t *testing.T) {
	w := politicsWorld()
	p := &w.Politics
	want := incomeFromGov * p.Government.Influence / 100
	for _, f := range p.Factions {
		want += incomeFromFactions * f.Power * f.Influence / 100
	}
	if got := w.InfluenceIncome(); !near(got, want) {
		t.Errorf("income %g, want %g", got, want)
	}
	before := p.Points
	months(w, 1)
	if p.Points <= before {
		t.Error("no income")
	}
}

func TestCabalActions(t *testing.T) {
	w := politicsWorld()
	p := &w.Politics
	p.Points = 1000
	f := &p.Factions[Labor]

	inf, cost := f.Influence, p.SwayCost(Labor)
	if err := w.Apply(Sway{Faction: Labor}); err != nil || f.Influence != inf+swayGain || p.Points != 1000-cost {
		t.Errorf("sway: %v, influence %g, points %g", err, f.Influence, p.Points)
	}
	sat := f.Satisfaction
	w.Apply(Propaganda{Faction: Labor, Up: false})
	if f.Satisfaction != sat-propagandaShift {
		t.Error("propaganda down")
	}
	sup := p.Government.Support
	w.Apply(BackLeader{})
	if p.Government.Support != min(sup+backLeaderGain, 100) {
		t.Error("back leader")
	}
	power := f.Power
	w.Apply(Suppress{Faction: Labor})
	if f.Power >= power || f.Suppressed != w.Time+suppressTime {
		t.Errorf("suppress: power %g, was %g", f.Power, power)
	}
	for range 4 {
		if err := w.Apply(Reform{Form: Technocracy}); err != nil {
			t.Fatal(err)
		}
	}
	if p.Government.Form != Technocracy {
		t.Errorf("four reforms left a %v", p.Government.Form)
	}
	p.Points = 1
	if w.Apply(Sway{Faction: Labor}) == nil {
		t.Error("action without influence accepted")
	}
}

func TestCoup(t *testing.T) {
	won := 0
	for seed := range uint64(40) {
		w := politicsWorld()
		w.Seed, w.rng, w.rngSrc = seed, nil, nil
		p := &w.Politics
		p.Points = 100
		p.Factions[MilitaryFaction].Influence = 100
		p.Government.Support = 30
		w.Apply(Coup{})
		if p.Government.Form == Junta {
			won++
			if p.Government.Influence != 80 {
				t.Error("cabal coup does not give control")
			}
		}
		if p.Points != 100-coupCost {
			t.Error("coup cost")
		}
	}
	// Chance is 1 - 30/150 = 0.8.
	if won < 24 || won > 39 {
		t.Errorf("%d of 40 coups won, want about 32", won)
	}
}

func TestCompliance(t *testing.T) {
	w := politicsWorld()
	order := AddBuildItem{Colony: 0, Type: Farm, Product: Food}
	for range 50 {
		if w.Apply(order) != nil {
			t.Fatal("order ignored at high influence")
		}
	}
	w.Politics.Government.Influence = 20 // obeys 40% of orders
	ignored := 0
	for range 200 {
		if w.Apply(order) == errIgnored {
			ignored++
		}
	}
	if ignored < 90 || ignored > 150 {
		t.Errorf("%d of 200 orders ignored at influence 20, want about 120", ignored)
	}
	for range 50 {
		if w.Apply(Sway{Faction: Labor}) == errIgnored {
			t.Fatal("the government ignored a cabal action")
		}
	}
}

func TestGovernmentPreferences(t *testing.T) {
	w := politicsWorld()
	c := &w.Colonies[0]
	c.Construction.Priority = [NumCategories]float64{CatResearch: 9}
	if w.constructionPriority(c) != c.Construction.Priority {
		t.Error("player policy not used at high influence")
	}
	w.Research.Auto.Policy = [NumFields]float64{Physics: 9}
	w.Politics.Government.Influence = 10
	if w.constructionPriority(c) == c.Construction.Priority || w.researchPolicy() == w.Research.Auto.Policy {
		t.Error("player policy used at low influence")
	}
	w.Politics.Government.Form = Junta
	w.updateFactionSizes()
	if p := w.constructionPriority(c); p[CatMilitary] <= p[CatResearch] {
		t.Errorf("junta does not prefer defense: %v", p)
	}
}

func TestElections(t *testing.T) {
	w := politicsWorld()
	g := &w.Politics.Government
	first := g.Leader.Name
	w.Time = w.Politics.NextVote
	g.Support = 80
	w.regimeStep()
	if g.Leader.Name != first || g.Leader.Terms != 1 {
		t.Error("popular leader not re-elected")
	}
	w.Time = w.Politics.NextVote
	w.regimeStep()
	if g.Leader.Terms != 0 || g.Leader.Since != w.Time {
		t.Error("term limit ignored")
	}
	w.Time = w.Politics.NextVote
	g.Support = 20
	since := g.Leader.Since
	w.regimeStep()
	if g.Leader.Since == since {
		t.Error("unpopular leader re-elected")
	}
}

func TestSpontaneousCoup(t *testing.T) {
	w := politicsWorld()
	w.Politics.Government.Support = 0
	w.Politics.Factions[MilitaryFaction].Power = 0.5
	for range 100 {
		w.regimeStep()
		w.Politics.Factions[MilitaryFaction].Power = 0.5
		if w.Politics.Government.Form == Junta {
			return
		}
		w.Politics.Government.Support = 0
	}
	t.Error("no coup in 100 months of zero support")
}

func TestRevolution(t *testing.T) {
	w := politicsWorld()
	w.Politics.Government.Support = 90 // no coup
	w.Colonies[0].Stability = 10
	for i := 1; i <= revolutionMonths; i++ {
		w.regimeStep()
		if (w.Politics.Government.Form != Republic) != (i == revolutionMonths) {
			t.Fatalf("form %v after %d months", w.Politics.Government.Form, i)
		}
		w.Politics.Government.Support = 90
	}
}

func TestSecessionAndLoss(t *testing.T) {
	w := politicsWorld()
	id := shipAtMars(w, 2, Stockpile{})
	applyNow(w, FoundColony{Ship: id})
	mars := &w.Colonies[1]
	mars.Unrest = SecessionStage
	for range secessionMonths {
		mars.Unrest = SecessionStage
		w.secessionStep()
	}
	if mars.Owner == 0 || len(w.Polities) != 1 {
		t.Fatal("colony did not secede")
	}
	if w.Apply(AddBuildItem{Colony: 1, Type: Farm, Product: Food}) == nil {
		t.Error("order to a seceded colony accepted")
	}
	w.Colonies[0].Unrest = SecessionStage
	for range 10 {
		w.Colonies[0].Unrest = SecessionStage
		w.secessionStep()
	}
	if w.Colonies[0].Owner != 0 {
		t.Error("the capital seceded")
	}

	w.checkLoss()
	if w.Lost != nil {
		t.Fatal("lost with people left")
	}
	w.Colonies[0].Pops[0].Size = 0
	w.Research.Known[TechFusionReactor] = true
	w.Time = 10 * Year
	w.checkLoss()
	s := w.Lost
	if s == nil || s.Years != 10 || s.Technologies != 1 || s.PeakPopulation < 7e9 || s.Cause == "" {
		t.Errorf("summary %+v", s)
	}
}

func TestPoliticsAutomation(t *testing.T) {
	w := politicsWorld()
	p := &w.Politics
	p.Points = 100
	act, _, _ := w.chooseAct()
	if act.Kind != ActSway {
		t.Errorf("calm, supported: %v, want sway", act)
	}
	p.Government.Support = 20
	if act, _, _ = w.chooseAct(); act.Kind != ActBackLeader {
		t.Errorf("low support: %v", act)
	}
	w.Colonies[0].Stability = 10
	p.Factions[Clergy].Satisfaction = 5
	if act, _, _ = w.chooseAct(); act.Kind != ActPropaganda || act.Faction != Clergy {
		t.Errorf("unrest: %v, want propaganda for the clergy", act)
	}

	for _, mode := range []AutoMode{Manual, Advised, Automatic} {
		w := politicsWorld()
		w.Politics.Auto.Mode = mode
		w.Politics.Points = 100
		w.automatePolitics()
		spent := w.Politics.Points < 100
		switch {
		case mode == Manual && (spent || w.Politics.Auto.Proposal != nil):
			t.Error("manual acted")
		case mode == Advised && (spent || w.Politics.Auto.Proposal == nil):
			t.Error("advised: no proposal or spent")
		case mode == Automatic && !spent:
			t.Error("automatic did nothing")
		}
		if mode == Advised {
			w.Apply(AcceptPoliticsProposal{})
			if w.Politics.Points >= 100 {
				t.Error("accepted proposal not carried out")
			}
		}
	}
	w = politicsWorld()
	w.Politics.Auto.Mode = Automatic
	w.Politics.Points = autoReserve + 1
	w.automatePolitics()
	if w.Politics.Points != autoReserve+1 {
		t.Error("automation spent its reserve")
	}
}
