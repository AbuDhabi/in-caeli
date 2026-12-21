package sim

import (
	"slices"
	"testing"
)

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
		w, c := bareColony(1e8, Facility{Type: Farm, Product: Food, Count: 1}, Facility{Type: NuclearPlant, Count: 1})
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

func TestLoyaltyFollowsSatisfaction(t *testing.T) {
	w := politicsWorld()
	f := &w.Politics.Factions[Labor]
	f.Satisfaction, f.Loyalty = 90, 20
	w.politicsStep()
	if f.Loyalty <= 20 || f.Loyalty >= f.Satisfaction {
		t.Errorf("loyalty %g after a month toward satisfaction %g", f.Loyalty, f.Satisfaction)
	}
	if g := w.Politics.Government.Support; !near(g, w.coalitionMean(func(f *Faction) float64 { return f.Loyalty })) {
		t.Errorf("support %g is not the coalition's loyalty", g)
	}
}

func TestGovernmentActions(t *testing.T) {
	w := politicsWorld()
	p := &w.Politics
	labor, clergy := &p.Factions[Labor], &p.Factions[Clergy]
	labor.Satisfaction = 50

	// Pleasing labor angers the others; the second time works half as well
	// and angers twice as much.
	loyal := clergy.Loyalty
	if err := w.Apply(Propaganda{Faction: Labor, Up: true}); err != nil || labor.Satisfaction != 50+propagandaShift || clergy.Loyalty != loyal-favoritismAnger {
		t.Fatalf("please: %v, labor %g, clergy loyalty %g", err, labor.Satisfaction, clergy.Loyalty)
	}
	w.Apply(Propaganda{Faction: Labor, Up: true})
	if !near(labor.Satisfaction, 50+1.5*propagandaShift) || !near(clergy.Loyalty, loyal-3*favoritismAnger) {
		t.Errorf("second please: labor %g, clergy loyalty %g", labor.Satisfaction, clergy.Loyalty)
	}
	// Fatigue wears off in about a year.
	months(w, 24)
	if labor.Fatigue > 1e-9 {
		t.Errorf("fatigue %g after two years", labor.Fatigue)
	}

	loyal = clergy.Loyalty
	sat := clergy.Satisfaction
	w.Apply(Propaganda{Faction: Clergy})
	if clergy.Satisfaction != sat-propagandaShift || clergy.Loyalty != loyal-smearAnger {
		t.Error("smear")
	}
	power := labor.Power
	w.Apply(Suppress{Faction: Labor})
	if labor.Power >= power || labor.Suppressed != w.Time+suppressTime {
		t.Errorf("suppress: power %g, was %g", labor.Power, power)
	}

	// Reform: four pushes; factions with less power in a technocracy lose
	// loyalty.
	loyal = clergy.Loyalty
	for range 4 {
		w.Apply(Reform{Form: Technocracy})
		p.Government.Fatigue = 0
	}
	if p.Government.Form != Technocracy || clergy.Loyalty >= loyal {
		t.Errorf("four reforms: %v, clergy loyalty %g (was %g)", p.Government.Form, clergy.Loyalty, loyal)
	}

	// Replace the leader with a candidate; the coalition is unhappy.
	cand := p.Candidates[1]
	coal := p.Coalition()[0]
	loyal = p.Factions[coal].Loyalty
	if err := w.Apply(ReplaceLeader{Candidate: 1}); err != nil || p.Government.Leader.Name != cand.Name || len(p.Candidates) != numCandidates {
		t.Errorf("replace leader: %v, leader %s, %d candidates", err, p.Government.Leader.Name, len(p.Candidates))
	}
	if p.Factions[coal].Loyalty != max(0, loyal-replaceAnger) {
		t.Error("coalition did not lose loyalty over the new leader")
	}
	if w.Apply(ReplaceLeader{Candidate: 5}) == nil {
		t.Error("appointed a candidate that does not exist")
	}
}

func TestCoupChance(t *testing.T) {
	w := politicsWorld()
	p := &w.Politics
	mil := &p.Factions[MilitaryFaction]
	mil.Loyalty = 60
	if w.CoupChance() != 0 {
		t.Error("coup risk with a loyal military")
	}
	mil.Loyalty = 15
	base := w.CoupChance()
	p.Government.Progress = 50
	if base <= 0 || !near(w.CoupChance(), 1.5*base) {
		t.Errorf("coup chance %g, with half a reform %g", base, w.CoupChance())
	}
}

func TestLoyaltyOutput(t *testing.T) {
	w := politicsWorld()
	c := &w.Colonies[0]
	c.addFacilities(ResearchLab, 0, 10)
	c.addFacilities(School, 0, -c.Count(School, 0)) // schools do not depend on loyalty
	w.produce(c)
	full := c.ResearchPoints
	w.Politics.Factions[Scientists].Loyalty = 0
	w.produce(c)
	if !near(c.ResearchPoints, full/2) {
		t.Errorf("research at loyalty 0: %g of %g", c.ResearchPoints, full)
	}
	if w.LoyaltyOutput(Scientists) != 0.5 || w.LoyaltyOutput(Labor) != 1 {
		t.Error("loyalty output")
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
	mil := &w.Politics.Factions[MilitaryFaction]
	for range 100 {
		mil.Loyalty, mil.Power = 0, 0.5
		w.regimeStep()
		if w.Politics.Government.Form == Junta {
			if mil.Loyalty != winnerLoyalty {
				t.Error("the military is not loyal to its junta")
			}
			return
		}
	}
	t.Error("no coup in 100 months of a disloyal military")
}

func TestRevolution(t *testing.T) {
	w := politicsWorld()
	w.Politics.Factions[MilitaryFaction].Loyalty = 90 // no coup
	w.Colonies[0].Stability = 10
	for i := 1; i <= revolutionMonths; i++ {
		w.regimeStep()
		if (w.Politics.Government.Form != Republic) != (i == revolutionMonths) {
			t.Fatalf("form %v after %d months", w.Politics.Government.Form, i)
		}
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
	if _, ok := w.chooseAct(); ok {
		t.Error("acted with calm colonies and a loyal coalition")
	}
	coal := p.Coalition()[0]
	p.Factions[coal].Loyalty = 10
	if act, ok := w.chooseAct(); !ok || act.Faction != coal {
		t.Errorf("disloyal coalition: %v, want propaganda for the %v", act, coal)
	}
	w.Colonies[0].Stability = 10
	p.Factions[Clergy].Satisfaction = 5
	if act, _ := w.chooseAct(); act.Faction != Clergy {
		t.Errorf("unrest: %v, want propaganda for the clergy", act)
	}
	p.Factions[Clergy].Fatigue = 1
	if act, _ := w.chooseAct(); act.Faction == Clergy {
		t.Error("automation ignores fatigue")
	}

	for _, mode := range []AutoMode{Manual, Advised, Automatic} {
		w := politicsWorld()
		w.Politics.Auto.Mode = mode
		w.Colonies[0].Stability = 10
		w.automatePolitics()
		acted := false
		for _, f := range w.Politics.Factions {
			acted = acted || f.Fatigue > 0
		}
		switch {
		case mode == Manual && (acted || w.Politics.Auto.Proposal != nil):
			t.Error("manual acted")
		case mode == Advised && (acted || w.Politics.Auto.Proposal == nil):
			t.Error("advised: no proposal or acted")
		case mode == Automatic && !acted:
			t.Error("automatic did nothing")
		}
		if mode == Advised {
			k := w.Politics.Auto.Proposal.Faction
			w.Apply(AcceptPoliticsProposal{})
			if w.Politics.Factions[k].Fatigue == 0 {
				t.Error("accepted proposal not carried out")
			}
		}
	}
}

func TestReformLosers(t *testing.T) {
	var p Politics
	p.Government.Form = Republic
	got := p.ReformLosers(Junta)
	want := []FactionKind{Labor, Scientists, Colonists}
	if !slices.Equal(got, want) {
		t.Errorf("republic to junta: %v, want %v", got, want)
	}
	p.Government.Form = Junta
	if got := p.ReformLosers(Republic); !slices.Equal(got, []FactionKind{Industrialists, MilitaryFaction}) {
		t.Errorf("junta to republic: %v", got)
	}
}
