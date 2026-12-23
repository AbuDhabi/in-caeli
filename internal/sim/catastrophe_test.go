package sim

import (
	"math"
	"testing"
)

func TestPolicies(t *testing.T) {
	w := testWorld()
	w.startPolitics()
	if applyNow(w, SetPolicy{Policy: PolicySafety, On: true}) == nil {
		t.Error("safety regulation without a dangerous technology")
	}
	if applyNow(w, SetPolicy{Policy: PolicyWombs, On: true}) == nil {
		t.Error("artificial wombs without the technology")
	}

	// Safety regulation: half the dangerous bonus, industrialists unhappier.
	w.learn(TechSelfReplicators)
	before, ind := w.Modifier(ModIndustry), w.SatisfactionTarget(Industrialists)
	if err := applyNow(w, SetPolicy{Policy: PolicySafety, On: true}); err != nil {
		t.Fatal(err)
	}
	if got, want := w.Modifier(ModIndustry), before/2*1.5; math.Abs(got-want) > 1e-9 {
		t.Errorf("industry modifier %g under regulation, want %g", got, want)
	}
	if got := w.SatisfactionTarget(Industrialists); got != max(ind+Policies[PolicySafety].Satisfaction[Industrialists], 0) {
		t.Errorf("industrialists' target %g, was %g", got, ind)
	}

	// Pronatalism: more births, fewer workers. Wombs: a fertility floor.
	c := &w.Colonies[0]
	c.Prosperity = 100
	low := w.Fertility(c)
	share := w.workShare(c)
	applyNow(w, SetPolicy{Policy: PolicyPronatalism, On: true})
	if w.Fertility(c) != low*pronatalBirths || w.workShare(c) != share*pronatalWork {
		t.Errorf("pronatalism: fertility %g, work share %g", w.Fertility(c), w.workShare(c))
	}
	applyNow(w, SetPolicy{Policy: PolicyPronatalism, On: false})
	w.learn(TechArtificialWombs)
	cl := w.SatisfactionTarget(Clergy)
	applyNow(w, SetPolicy{Policy: PolicyWombs, On: true})
	if w.Fertility(c) != wombsFertility || w.BirthsBelowDeaths(c) {
		t.Errorf("wombs: fertility %g", w.Fertility(c))
	}
	if got := w.SatisfactionTarget(Clergy); got != max(cl+Policies[PolicyWombs].Satisfaction[Clergy], 0) {
		t.Errorf("clergy target %g, was %g", got, cl)
	}
	// A forgotten technology turns its policy off in effect.
	w.forget(TechArtificialWombs)
	if w.Fertility(c) == wombsFertility {
		t.Error("wombs still work after the technology was forgotten")
	}
}

func TestProsperityAndDecadence(t *testing.T) {
	w := testWorld()
	c := &w.Colonies[0]
	met := [NumNeeds]float64{1, 1, 1, 1}
	for range 12 * 50 {
		w.updateSociety(c, met)
	}
	if math.Abs(c.Prosperity-50) > 1e-6 || !w.BirthsBelowDeaths(c) {
		t.Errorf("after 50 good years: prosperity %g, fertility %g", c.Prosperity, w.Fertility(c))
	}
	// Decadence rose over the 40 years from prosperity 10.
	if c.Decadence != 1 || SocietyHint(c) != "decadent" {
		t.Errorf("decadence %g (%s)", c.Decadence, SocietyHint(c))
	}
	if got := w.workShare(c); math.Abs(got-WorkforceShare*(1-decadenceWork)) > 1e-12 {
		t.Errorf("work share %g", got)
	}
	// Hardship: prosperity falls twice as fast, decadence over 5 years.
	hard := met
	hard[NeedFood] = 0.5
	for range 12 * 5 {
		w.updateSociety(c, hard)
	}
	if math.Abs(c.Prosperity-40) > 1e-6 || c.Decadence > 1e-9 {
		t.Errorf("after 5 hard years: prosperity %g, decadence %g", c.Prosperity, c.Decadence)
	}
}

// disasterWorld has the home colony with 10 million people and facilities.
func disasterWorld() (*World, *Colony) {
	w := testWorld()
	c := &w.Colonies[0]
	c.Pops[0].Size = 1e7
	c.Stability = 80
	c.addFacilities(NuclearPlant, 0, 10)
	c.addFacilities(Factory, Components, 10)
	staff(c)
	return w, c
}

// staff puts every facility of c to work.
func staff(c *Colony) {
	for i := range c.Facilities {
		c.Facilities[i].Staffed = 1
	}
}

// strike runs f until it changes c's population, at most n times.
func strike(c *Colony, n int, f func()) bool {
	pop := c.Population()
	for range n {
		f()
		if c.Population() != pop {
			return true
		}
	}
	return false
}

func TestAccidents(t *testing.T) {
	w, c := disasterWorld()
	reactors := c.countType(NuclearPlant)
	if strike(c, 1000, func() { w.accidents(c) }) {
		t.Fatal("accident without a dangerous technology")
	}
	w.learn(TechAntimatterCatalysis)
	outcomes := map[string]int{}
	for seed := range uint64(300) {
		w, c = disasterWorld()
		w.Seed, w.rng = seed, nil
		w.learn(TechAntimatterCatalysis)
		w.Disasters = DisastersFrequent
		c.Stability = 10
		c.Decadence = 0.5
		factories := c.Count(Factory, Components)
		if !strike(c, 100000, func() { w.accidents(c) }) {
			t.Fatal("no accident in 100 000 months")
		}
		switch {
		case c.Population() == 0:
			if c.Facilities != nil || w.Bodies[c.Body].Habitability != 0 {
				t.Error("ended world kept facilities or habitability")
			}
			outcomes["end"]++
		case c.Population() == 1e7/2:
			if got := c.Count(Factory, Components); got != factories-factories/2 {
				t.Errorf("devastated: %d factories of %d", got, factories)
			}
			if c.Decadence != 0 {
				t.Errorf("devastated: decadence %g, want 0", c.Decadence)
			}
			outcomes["devastated"]++
		default:
			if c.Population() != 1e7-accidentDeaths || c.countType(NuclearPlant) != reactors-1 {
				t.Errorf("minor: %d people, %d plants", c.Population(), c.countType(NuclearPlant))
			}
			if want := 0.5 * (1 - 2*accidentDeaths/1e7); math.Abs(c.Decadence-want) > 1e-12 {
				t.Errorf("minor: decadence %g, want %g", c.Decadence, want)
			}
			outcomes["minor"]++
		}
	}
	if outcomes["minor"] < 250 || outcomes["devastated"] == 0 {
		t.Errorf("outcomes %v", outcomes)
	}
}

// TestIdleFacilitiesAreSafe checks that only running facilities risk
// accidents.
func TestIdleFacilitiesAreSafe(t *testing.T) {
	w, c := disasterWorld()
	w.learn(TechAntimatterCatalysis)
	for i := range c.Facilities {
		c.Facilities[i].Staffed = 0
	}
	if strike(c, 100000, func() { w.accidents(c) }) {
		t.Error("an idle plant had an accident")
	}
}

func TestRiskFactors(t *testing.T) {
	count := func(edit func(w *World, c *Colony)) int {
		w, c := disasterWorld()
		w.learn(TechAntimatterCatalysis)
		c.addFacilities(NuclearPlant, 0, 1000-c.countType(NuclearPlant)) // 20% a year
		staff(c)
		edit(w, c)
		n := 0
		for range 12 * 2000 {
			if strike(c, 1, func() { w.accidents(c) }) {
				n++
				c.Pops[0].Size = 1e7
				c.Facilities = nil
				c.addFacilities(NuclearPlant, 0, 1000)
				staff(c)
			}
		}
		return n
	}
	base := count(func(w *World, c *Colony) {})
	tests := []struct {
		name   string
		edit   func(w *World, c *Colony)
		factor float64
	}{
		{"unstable", func(w *World, c *Colony) { c.Stability = 20 }, 2},
		{"regulated", func(w *World, c *Colony) { w.Policies[PolicySafety] = true }, 0.5},
		{"rare", func(w *World, c *Colony) { w.Disasters = DisastersRare }, 0.5},
		{"frequent", func(w *World, c *Colony) { w.Disasters = DisastersFrequent }, 2},
	}
	for _, tt := range tests {
		got := float64(count(tt.edit)) / float64(base)
		if math.Abs(got-tt.factor) > 0.25*tt.factor {
			t.Errorf("%s: %g times the base rate (%d accidents), want %g", tt.name, got, base, tt.factor)
		}
	}
}

func TestNaturalDisasters(t *testing.T) {
	// Impacts: undefended colonies are hit, heavily defended ones mostly not.
	hits := func(defs int) int {
		n := 0
		for range 2000 {
			w, c := disasterWorld()
			w.Disasters = DisastersFrequent
			c.addFacilities(Defense, 0, defs)
			if strike(c, 1200, func() { w.naturalDisasters(c) }) {
				n++
			}
		}
		return n
	}
	if open, shielded := hits(0), hits(30); shielded*10 > open {
		t.Errorf("impacts: %d of 2000 undefended colonies hit, %d defended", open, shielded)
	}

	// Flares hit red dwarf colonies unless the air is thick.
	w, c := disasterWorld()
	w.Systems = []System{{Star: StarSummary{Stage: MainSequence, Class: ClassM}}}
	c.Stock[Electronics] = 100
	plants := c.Count(NuclearPlant, 0)
	for range 12 * 1000 {
		if w.naturalDisasters(c); c.Count(NuclearPlant, 0) < plants {
			break
		}
	}
	if c.Count(NuclearPlant, 0) != plants-max(1, plants/10) || c.Stock[Electronics] != 50 {
		t.Errorf("flare: %d power plants, %g electronics", c.Count(NuclearPlant, 0), c.Stock[Electronics])
	}
	w.Bodies[c.Body].Atmosphere = AtmThick
	c.Stock[Electronics] = 100
	for range 12 * 1000 {
		w.naturalDisasters(c)
	}
	if c.Stock[Electronics] != 100 {
		t.Error("a flare got through thick air")
	}

	// Supervolcanoes halve farm output for 3 years.
	w, c = disasterWorld()
	for range 12 * 10000 {
		if w.naturalDisasters(c); c.FoodCutUntil > 0 {
			break
		}
	}
	if c.FoodCutUntil != w.Time+volcanoYears*Year {
		t.Fatalf("no supervolcano: until %v", c.FoodCutUntil)
	}
	c.addFacilities(Farm, Food, 1)
	// Same farm staffing both days: the farm is staffed before the
	// others, whose inputs come and go.
	c.StaffManual = true
	for i := range c.Facilities {
		if c.Facilities[i].Type != Farm {
			c.Facilities[i].Weight = 0
		}
	}
	c.Stock[Food] = 0
	w.produce(c)
	normal := c.Produced[Food]
	c.FoodCutUntil = 0
	c.Stock[Food] = 0
	w.produce(c)
	if c.Produced[Food] == 0 || math.Abs(normal-volcanicFood*c.Produced[Food]) > 1e-9*c.Produced[Food] {
		t.Errorf("farm output %g during the volcanic winter, %g after", normal, c.Produced[Food])
	}
}

func TestKnowledgeDecay(t *testing.T) {
	w := testWorld()
	w.learn(TechFusionReactor)
	w.learn(TechAntimatterCatalysis)
	power := w.Modifier(ModNuclear)
	w.Research.Daily = decayFloor - 1
	for range decayAfter - 1 {
		w.knowledgeDecay()
	}
	if !w.Research.Known[TechAntimatterCatalysis] {
		t.Fatal("forgot too early")
	}
	w.knowledgeDecay()
	if w.Research.Known[TechAntimatterCatalysis] || !w.Research.Known[TechFusionReactor] || !w.Research.Forgotten[TechAntimatterCatalysis] {
		t.Fatal("did not forget the latest technology, or cannot learn it again")
	}
	if got := w.Modifier(ModNuclear); math.Abs(got-power/1.3) > 1e-9 {
		t.Errorf("power modifier %g after forgetting, want %g", got, power/1.3)
	}
	for range decayEveryMonth {
		w.knowledgeDecay()
	}
	if w.Research.Known[TechFusionReactor] || !w.Research.Forgotten[TechFusionReactor] {
		t.Error("second loss: reactor still known, or not marked forgotten")
	}
	w.Research.Daily = decayFloor
	w.knowledgeDecay()
	if w.Research.LowMonths != 0 {
		t.Error("research recovered but the count did not reset")
	}
}

func TestEventKeys(t *testing.T) {
	seen := map[string]bool{}
	for k := range NumEventKinds {
		if key := k.Key(); key == "" || seen[key] {
			t.Errorf("kind %d: key %q empty or duplicate", k, key)
		}
		seen[k.Key()] = true
	}
}
