package sim

import (
	"bytes"
	"math"
	"slices"
	"testing"
)

// societyWorld is politicsWorld with a colony of a million people on Mars.
func societyWorld() (w *World, home, mars *Colony) {
	w = politicsWorld()
	w.Politics.Government.Leader.Traits = nil
	w.Colonies = append(w.Colonies, Colony{ID: 1, Body: 2, Name: "Mars", Stability: 50,
		Pops: []Pop{{Species: "human", Size: 1e6}}})
	w.startJobs(&w.Colonies[1])
	return w, &w.Colonies[0], &w.Colonies[1]
}

// enact learns p's technology and turns p on.
func enact(t *testing.T, w *World, p PolicyID) {
	t.Helper()
	if techs := Policies[p].Techs; len(techs) > 0 {
		w.learn(techs[0])
	}
	if err := w.Apply(SetPolicy{Policy: p, On: true}); err != nil {
		t.Fatal(err)
	}
}

func partOf(w *World, c *Colony, name string) float64 {
	for _, p := range w.StabilityBreakdown(c) {
		if p.Name == name {
			return p.Value
		}
	}
	return 0
}

// closeTo compares floats that may be 0 or negative.
func closeTo(got, want float64) bool { return math.Abs(got-want) <= 1e-9*max(1, math.Abs(want)) }

func TestSocietyLine(t *testing.T) {
	for _, id := range Lines[Society] {
		tech := &Techs[id]
		if tech.Core != (id == TechPlanetaryAdministration) {
			t.Errorf("%s: core %v", tech.Name, tech.Core)
		}
		// Every policy a Society technology names exists and needs it.
		for _, e := range tech.Effects {
			if e.Kind == UnlockPolicy && !slices.ContainsFunc(Policies[:], func(p PolicyInfo) bool {
				return p.Name == e.Name && slices.Contains(p.Techs, id)
			}) {
				t.Errorf("%s: no policy %q", tech.Name, e.Name)
			}
		}
	}
}

func TestPolicyTable(t *testing.T) {
	for p, info := range Policies {
		if info.Name == "" {
			t.Errorf("policy %d has no name", p)
		}
		for _, x := range info.Excludes {
			if !slices.Contains(Policies[x].Excludes, PolicyID(p)) {
				t.Errorf("%v excludes %v, but not the other way round", info.Name, x)
			}
		}
	}
}

func TestSocietyModifiers(t *testing.T) {
	for _, tt := range []struct {
		tech TechID
		mod  Modifier
		want float64
	}{
		{TechPlannedEconomy, ModIndustry, 0.1},
		{TechBehavioralEconomics, ModIndulgenceNeed, -0.15},
		{TechPredictionMarkets, ModIndustry, 0.15},
		{TechPostScarcity, ModIndustry, 0.25},
		{TechPostScarcity, ModIndulgences, 0.5},
		{TechCenturyPlanning, ModFacilityCost, -0.2},
		{TechUniversalEducation, ModResearch, 0.2},
		{TechDigitalGovernment, ModLabor, 0.25},
	} {
		w := &World{} // no other technology
		w.learn(tt.tech)
		if got := w.Modifier(tt.mod) - 1; !closeTo(got, tt.want) {
			t.Errorf("%s: %v %+g, want %+g", Techs[tt.tech].Name, tt.mod, got, tt.want)
		}
	}
}

func TestPolicySatisfaction(t *testing.T) {
	for _, tt := range []struct {
		policy PolicyID
		form   GovForm
		want   [NumFactionKinds]float64 // change of the satisfaction targets
	}{
		{PolicyPredictivePolicing, Republic, [NumFactionKinds]float64{Labor: -5}},
		{PolicyFederation, Republic, [NumFactionKinds]float64{Colonists: 10, MilitaryFaction: -10}},
		{PolicyHeritage, Republic, [NumFactionKinds]float64{Clergy: 5, Scientists: -5}},
		{PolicyAssemblies, Republic, [NumFactionKinds]float64{Labor: 10, Colonists: 10, Industrialists: -10, MilitaryFaction: -5}},
		{PolicySurveillance, Republic, [NumFactionKinds]float64{Labor: -10, Scientists: -10}},
		{PolicyBasicIncome, Republic, [NumFactionKinds]float64{Labor: 15}},
		{PolicyFrontierMyth, Republic, [NumFactionKinds]float64{Industrialists: -5}},
		{PolicySocialCredit, Republic, [NumFactionKinds]float64{Labor: -5, Scientists: -10, Clergy: -5}},
		{PolicyCharteredCompanies, Republic, [NumFactionKinds]float64{Colonists: -15}},
		{PolicyLiquidDemocracy, Republic, [NumFactionKinds]float64{5, 5, -5, 5, 5, 5}},
		{PolicyLiquidDemocracy, Junta, [NumFactionKinds]float64{MilitaryFaction: -10}},
		{PolicyCognitiveLiberty, Republic, [NumFactionKinds]float64{Scientists: 15, Labor: 5}},
	} {
		w, home, mars := societyWorld()
		w.Politics.Government.Form = tt.form
		// Targets away from 0 and 100, where they are clamped.
		for _, c := range []*Colony{home, mars} {
			c.Share = [NumJobs]float64{}
			c.Share[JobLifeSupport] = w.JobNeed(c, JobLifeSupport) // but no indulgences
			c.Share[JobIndustry], c.Share[JobResearch] = jobWanted/2, jobWanted/2
		}
		var before [NumFactionKinds]float64
		for k := range NumFactionKinds {
			before[k] = w.SatisfactionTarget(k)
		}
		enact(t, w, tt.policy)
		for k := range NumFactionKinds {
			if got := w.SatisfactionTarget(k) - before[k]; !closeTo(got, tt.want[k]) {
				t.Errorf("%v in a %v: %v %+g, want %+g", tt.policy, tt.form, k, got, tt.want[k])
			}
		}
	}
}

func TestSocietyStability(t *testing.T) {
	for _, tt := range []struct {
		name       string
		policies   []PolicyID
		center     bool
		part       string
		home, mars float64 // with 3 defense installations each
	}{
		{"nothing", nil, false, "distance from the capital", 0, -5},
		{"administrative center", nil, true, "distance from the capital", 0, 0},
		{"federation", []PolicyID{PolicyFederation}, false, "federation", 0, 5},
		{"social credit", []PolicyID{PolicySocialCredit}, false, "social credit", 10, 10},
		{"policing", nil, false, "policing", 6, 6},
		{"predictive policing", []PolicyID{PolicyPredictivePolicing}, false, "policing", 10, 10},
		{"surveillance", []PolicyID{PolicySurveillance}, false, "policing", 6, 6},
		{"both", []PolicyID{PolicyPredictivePolicing, PolicySurveillance}, false, "policing", 12, 12},
	} {
		w, home, mars := societyWorld()
		home.addFacilities(AdminCenter, -1) // the capital needs none
		home.addFacilities(Defense, 3)
		mars.addFacilities(Defense, 3)
		if tt.center {
			mars.addFacilities(AdminCenter, 1)
		}
		for _, p := range tt.policies {
			enact(t, w, p)
		}
		if h, m := partOf(w, home, tt.part), partOf(w, mars, tt.part); h != tt.home || m != tt.mars {
			t.Errorf("%s: %s %g at home, %g on Mars; want %g, %g", tt.name, tt.part, h, m, tt.home, tt.mars)
		}
	}
	w, home, _ := societyWorld()
	home.addFacilities(Defense, 50)
	enact(t, w, PolicySurveillance)
	if got := partOf(w, home, "policing"); got != 20 {
		t.Errorf("policing limit %g under surveillance, want 20", got)
	}
}

func TestAdminCenterBuilding(t *testing.T) {
	w, _, mars := societyWorld()
	mars.Pops[0].Size = 1e9 // enough industry for one
	if got, ok := w.chooseBuild(mars); !ok || got != AdminCenter {
		t.Errorf("Mars builds %v (%v), want an administrative center", got, ok)
	}
	add := func(c ColonyID) error { return AddBuildItem{Colony: c, Type: AdminCenter}.apply(w) }
	if add(0) == nil {
		t.Error("a second center at home")
	}
	if err := add(1); err != nil {
		t.Fatal(err)
	}
	if add(1) == nil {
		t.Error("a second center while one is queued")
	}
	mars.Queue = nil
	w.forget(TechPlanetaryAdministration)
	if got, ok := w.chooseBuild(mars); add(1) == nil || ok && got == AdminCenter {
		t.Error("a center without the technology")
	}
}

func TestPropagandaTechs(t *testing.T) {
	w := politicsWorld()
	labor, clergy := &w.Politics.Factions[Labor], &w.Politics.Factions[Clergy]
	labor.Satisfaction = 50
	w.learn(TechMediaAnalytics)
	w.learn(TechMemeticEngineering)
	loyal := clergy.Loyalty
	if err := w.Apply(Propaganda{Faction: Labor, Up: true}); err != nil {
		t.Fatal(err)
	}
	if labor.Satisfaction != 50+1.5*propagandaShift || clergy.Loyalty != loyal {
		t.Errorf("satisfaction %g, clergy loyalty %g; want %g, %g", labor.Satisfaction, clergy.Loyalty, 50+1.5*propagandaShift, loyal)
	}
	w.learn(TechDigitalGovernment)
	w.Politics.Government.Fatigue = 1
	months(w, 3)
	if !near(labor.Fatigue, 0.5) || !near(w.Politics.Government.Fatigue, 0.5) {
		t.Errorf("fatigue %g and %g after 3 months, want 0.5", labor.Fatigue, w.Politics.Government.Fatigue)
	}
}

func TestReformAndCoup(t *testing.T) {
	w := politicsWorld()
	w.Politics.Factions[MilitaryFaction].Loyalty = 10
	before := w.CoupChance()
	enact(t, w, PolicySurveillance)
	if got := w.CoupChance(); before == 0 || !near(got, before/2) {
		t.Errorf("coup chance %g under surveillance, %g before", got, before)
	}
	enact(t, w, PolicyLiquidDemocracy)
	if err := w.Apply(Reform{Form: Oligarchy}); err != nil || w.Politics.Government.Progress != 50 {
		t.Errorf("reform progress %g (%v), want 50", w.Politics.Government.Progress, err)
	}
}

func TestExcludedPolicies(t *testing.T) {
	w := politicsWorld()
	enact(t, w, PolicySurveillance)
	enact(t, w, PolicySocialCredit)
	enact(t, w, PolicyHeritage)
	enact(t, w, PolicyCognitiveLiberty)
	if w.Policies[PolicySurveillance] || w.Policies[PolicySocialCredit] || !w.Policies[PolicyHeritage] || !w.Policies[PolicyCognitiveLiberty] {
		t.Errorf("after cognitive liberty: %v", w.Policies)
	}
	enact(t, w, PolicySocialCredit)
	if w.Policies[PolicyCognitiveLiberty] || !w.Policies[PolicySocialCredit] {
		t.Errorf("after social credit: %v", w.Policies)
	}
}

func TestIndulgencePolicies(t *testing.T) {
	for _, tt := range []struct {
		name        string
		nudge, dole bool
		want        float64 // of the need
	}{{"base", false, false, 1}, {"behavioral economics", true, false, 0.85}, {"basic income", false, true, 1.2}, {"both", true, true, 0.85 * 1.2}} {
		w, c := bareColony(1e6)
		need, share := w.JobNeed(c, JobIndulgences), w.workShare(c)
		if tt.nudge {
			w.learn(TechBehavioralEconomics)
		}
		if tt.dole {
			enact(t, w, PolicyBasicIncome)
			share *= 0.95
		}
		if got := w.JobNeed(c, JobIndulgences); !near(got, tt.want*need) || !near(w.workShare(c), share) {
			t.Errorf("%s: indulgences need ×%g, want ×%g; working share %g", tt.name, got/need, tt.want, w.workShare(c))
		}
	}
}

func TestFiveYearPlans(t *testing.T) {
	w, c := bareColony(1e7)
	w.learn(TechPlannedEconomy)
	industry, indulged := w.IndustryPoints(c), w.Met(c, JobIndulgences)
	enact(t, w, PolicyFiveYearPlans)
	if i, g := w.IndustryPoints(c)/industry, w.Met(c, JobIndulgences)/indulged; !near(i, 1.25) || !near(g, 0.8) {
		t.Errorf("industry ×%g, indulgences ×%g; want ×1.25 and ×0.8", i, g)
	}
}

func TestCharteredCompanies(t *testing.T) {
	w, _, mars := societyWorld()
	before := w.IndustryPoints(mars)
	enact(t, w, PolicyCharteredCompanies)
	if got := w.IndustryPoints(mars) / before; !near(got, 1.25) {
		t.Errorf("industry ×%g, want ×1.25", got)
	}
	if w.charterFactor(&w.Colonies[0]) != 1 {
		t.Error("chartered companies work in the capital")
	}
	mars.Owner = 1
	if w.charterFactor(mars) != 1 {
		t.Error("chartered companies work in a seceded colony")
	}
}

func TestRestorativeJustice(t *testing.T) {
	for _, tt := range []struct {
		name  string
		start float64
		pull  float64 // share of the gap closed with the technology
	}{{"recovering", 20, 0.6}, {"falling", 100, 0.3}} {
		w, _, mars := societyWorld()
		w.learn(TechRestorativeJustice)
		mars.addFacilities(Defense, 5)
		mars.Stability = tt.start
		if tt.name == "falling" {
			mars.Share = [NumJobs]float64{JobIndustry: 1}
		}
		want := tt.start + tt.pull*(w.StabilityTarget(mars)-tt.start)
		if w.stabilityStep(); !near(mars.Stability, want) {
			t.Errorf("%s: stability %g, want %g", tt.name, mars.Stability, want)
		}
	}
	for _, known := range []bool{false, true} {
		w, _, mars := societyWorld()
		mars.addFacilities(Defense, 5)
		mars.Stability = 0
		mars.Share = [NumJobs]float64{JobIndustry: 1}
		if known {
			w.learn(TechRestorativeJustice)
		}
		w.stabilityStep()
		if mars.Unrest < Riots || (mars.Count(Defense) == 5) != known {
			t.Errorf("technology %v: %v, %d of 5 defenses left", known, mars.Unrest, mars.Count(Defense))
		}
	}
}

func TestWarLaw(t *testing.T) {
	for _, tt := range []struct {
		law      bool
		cost     float64
		relation float64 // the worst at which peace is accepted in an even war
	}{{false, 30, -40}, {true, 15, -70}} {
		for _, level := range []int{7, -1} { // aliens and seceded humans
			w, p := civWorld(7)
			p.Level, p.Contact = level, Contacted
			if tt.law {
				w.learn(TechInterstellarLaw)
			}
			if err := applyNow(w, DeclareWar{Polity: 1}); err != nil || p.Relation != -tt.cost {
				t.Errorf("law %v, level %d: relation %g after declaring war (%v)", tt.law, level, p.Relation, err)
			}
			p.Relation = tt.relation - 1
			if applyNow(w, OfferPeace{Polity: 1}) == nil {
				t.Errorf("law %v, level %d: peace at %g", tt.law, level, p.Relation)
			}
			p.Relation = tt.relation
			if err := applyNow(w, OfferPeace{Polity: 1}); err != nil {
				t.Errorf("law %v, level %d: %v at %g", tt.law, level, err, p.Relation)
			}
		}
	}
}

func TestRelationTechs(t *testing.T) {
	for _, level := range []int{7, -1} {
		w, p := civWorld(7)
		p.Level = level
		before := w.baseRelation(p)
		w.learn(TechNarrativeWarfare)
		if got := w.baseRelation(p) - before; got != 15 {
			t.Errorf("level %d: narrative warfare %+g, want +15", level, got)
		}
	}
	w, p := civWorld(7)
	p.Contact = Found
	if w.TraitsKnown(p) {
		t.Error("traits known before contact")
	}
	w.learn(TechXenosociology)
	if !w.TraitsKnown(p) {
		t.Error("traits unknown at first sight")
	}
	if w.meet(p, "test"); p.Relation != w.baseRelation(p)+20 {
		t.Errorf("first contact at %g, base %g", p.Relation, w.baseRelation(p))
	}
}

func TestFrontierMyth(t *testing.T) {
	w, home, mars := societyWorld()
	h, m := w.Fertility(home), w.Fertility(mars)
	enact(t, w, PolicyFrontierMyth)
	if w.Fertility(home) != h || !near(w.Fertility(mars), 1.5*m) {
		t.Errorf("fertility %g at home (was %g), %g on Mars (was %g)", w.Fertility(home), h, w.Fertility(mars), m)
	}
	if mars.Pops[0].Size = 1e8; !near(w.Fertility(mars), m) {
		t.Error("the frontier myth works at 100 million people")
	}
}

func TestDecadencePolicies(t *testing.T) {
	// Habitability 95, needs just met.
	rise, fall := decadenceRise/12, 0.05*decadenceHarsh/12
	for _, tt := range []struct {
		name              string
		heritage, century bool
		start, want       float64
	}{
		{"base", false, false, 0.7, 0.7 + rise - fall},
		{"heritage", true, false, 0.7, 0.7 + rise/2 - fall},
		{"century, below half", false, true, 0.3, 0.3 + rise - fall},
		{"century, at half", false, true, 0.5, 0.5},
		{"century, past half", false, true, 0.7, 0.5},
	} {
		w, c := bareColony(1e6)
		c.Decadence = tt.start
		if tt.heritage {
			enact(t, w, PolicyHeritage)
		}
		if tt.century {
			w.learn(TechCenturyPlanning)
		}
		c.Share[JobIndulgences] = w.JobNeed(c, JobIndulgences)
		if w.decay(c); !near(c.Decadence, tt.want) {
			t.Errorf("%s: decadence %g, want %g", tt.name, c.Decadence, tt.want)
		}
	}
}

func TestPoliciesSurviveSave(t *testing.T) {
	w := politicsWorld()
	enact(t, w, PolicyCognitiveLiberty)
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !got.policyOn(PolicyCognitiveLiberty) || got.policyOn(PolicyPronatalism) {
		t.Errorf("policies after loading: %v", got.Policies)
	}
}
