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

	// Safety regulation: half the dangerous bonuses, industrialists unhappier.
	w.learn(TechAntimatterCatalysis)
	home := &w.Colonies[0]
	home.Facilities[AutomatedFactory] = true
	before, ind := w.IndustryPoints(home), w.SatisfactionTarget(Industrialists)
	if err := applyNow(w, SetPolicy{Policy: PolicySafety, On: true}); err != nil {
		t.Fatal(err)
	}
	if got, want := w.IndustryPoints(home), before*1.15/1.3*(1+automatedGain/2)/(1+automatedGain); !near(got, want) {
		t.Errorf("industry %g under regulation, want %g", got, want)
	}
	if got := w.SatisfactionTarget(Industrialists); got != max(ind+Policies[PolicySafety].Satisfaction[Industrialists], 0) {
		t.Errorf("industrialists' target %g, was %g", got, ind)
	}

	// Pronatalism: more births, fewer workers. Wombs: a fertility floor.
	c := &w.Colonies[0]
	c.Decadence = 1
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

func TestDecadence(t *testing.T) {
	w := testWorld()
	c := &w.Colonies[0]
	c.Decadence = 1
	if SocietyHint(c) != "decadent" || !near(w.Fertility(c), 0.2) || !w.BirthsBelowDeaths(c) {
		t.Errorf("%s, fertility %g", SocietyHint(c), w.Fertility(c))
	}
	if got := w.workShare(c); math.Abs(got-WorkforceShare*(1-decadenceWork)) > 1e-12 {
		t.Errorf("work share %g", got)
	}
	// Want lowers it: 0.2 a year without life support and as much without
	// indulgences, but for what always raises it.
	c.Share = [NumJobs]float64{JobIndustry: 1}
	for range 12 {
		w.decay(c)
	}
	if got, want := 1-c.Decadence, 2*decadenceWant-decadenceRise+0.05*decadenceHarsh; math.Abs(got-want) > 1e-9 {
		t.Errorf("a year of want lowers decadence by %g, want %g", got, want)
	}
}

// safe are the facilities whose machines never rise up.
var safe = []FacilityType{Relay, Shipyard, Refinery, Fortifications, Processor, FieldGenerator, PropulsionLaser, AutomatedMine, DefenseLaser}

// disasterWorld has the home colony with 10 million people and every facility
// but the dangerous ones.
func disasterWorld() (*World, *Colony) {
	w := testWorld()
	c := &w.Colonies[0]
	c.Pops[0].Size = 1e7
	c.Stability = 80
	only(c, safe...)
	return w, c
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
	if strike(c, 1000, func() { w.accidents(c) }) {
		t.Fatal("accident without a dangerous technology")
	}
	w.learn(TechAntimatterCatalysis)
	c.Pops[0].Size = accidentPeople - 1
	if strike(c, 100000, func() { w.accidents(c) }) {
		t.Fatal("accident in a small colony")
	}
	outcomes := map[string]int{}
	left := 0 // facilities after devastation
	for seed := range uint64(300) {
		w, c = disasterWorld()
		w.Seed, w.rng = seed, nil
		w.learn(TechAntimatterCatalysis)
		w.Disasters = DisastersFrequent
		c.Stability = 10
		c.Decadence = 0.5
		c.Queue = []BuildItem{{Type: AutomatedLab, Progress: 100}}
		if !strike(c, 100000, func() { w.accidents(c) }) {
			t.Fatal("no accident in 100 000 months")
		}
		switch {
		case c.Population() == 0:
			if c.FacilityCount() != 0 || w.Bodies[c.Body].Habitability != 0 {
				t.Error("ended world kept facilities or habitability")
			}
			outcomes["end"]++
		case c.Population() == 1e7/2:
			left += c.FacilityCount()
			if c.Decadence != 0 {
				t.Errorf("devastated: decadence %g, want 0", c.Decadence)
			}
			outcomes["devastated"]++
		default:
			if c.Population() != 1e7-accidentDeaths || c.FacilityCount() != len(safe) || !near(c.Queue[0].Progress, 90) {
				t.Errorf("minor: %d people, %d facilities, project at %g", c.Population(), c.FacilityCount(), c.Queue[0].Progress)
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
	if share := float64(left) / float64(len(safe)*outcomes["devastated"]); share < 0.3 || share > 0.7 {
		t.Errorf("devastated: %.0f%% of the facilities left, want about half", 100*share)
	}
}

// TestRiskFactors counts antimatter accidents and uprisings over many years
// against the base rate.
func TestRiskFactors(t *testing.T) {
	const years = 100000
	count := func(edit func(w *World, c *Colony)) float64 {
		w, c := disasterWorld()
		w.learn(TechAntimatterCatalysis)
		edit(w, c)
		n := 0
		for range 12 * years {
			w.accidents(c)
			if c.Uprising != nil || c.Population() != 1e7 {
				n++
				c.Pops[0].Size, c.Uprising = 1e7, nil
				only(c)
				edit(w, c)
			}
			w.Events = nil
		}
		return float64(n)
	}
	lab := func(w *World, c *Colony) { only(c, AutomatedLab) }
	for _, tt := range []struct {
		name string
		edit func(w *World, c *Colony)
		want float64 // a year
	}{
		{"antimatter", func(w *World, c *Colony) {}, accidentRisk},
		{"unstable", func(w *World, c *Colony) { c.Stability = 20 }, 2 * accidentRisk},
		{"regulated", func(w *World, c *Colony) { w.Policies[PolicySafety] = true }, 0.5 * accidentRisk},
		{"rare", func(w *World, c *Colony) { w.Disasters = DisastersRare }, 0.5 * accidentRisk},
		{"frequent", func(w *World, c *Colony) { w.Disasters = DisastersFrequent }, 2 * accidentRisk},
		{"an automated lab too", lab, accidentRisk + uprisingRisk},
		{"with strong AI", func(w *World, c *Colony) { lab(w, c); w.Research.Known[TechStrongAI] = true }, accidentRisk + 2*uprisingRisk},
	} {
		got := count(tt.edit) / years
		if math.Abs(got-tt.want) > 0.25*tt.want {
			t.Errorf("%s: %g a year, want %g", tt.name, got, tt.want)
		}
	}
}

func TestNaturalDisasters(t *testing.T) {
	// Impacts: a defense laser stops half of them, with orbital fortresses 95%.
	hits := func(fortresses bool, fs ...FacilityType) float64 {
		n := 0
		for range 2000 {
			w, c := disasterWorld()
			w.Disasters = DisastersFrequent
			only(c, fs...)
			w.Research.Known[TechOrbitalFortresses] = fortresses
			if strike(c, 240, func() { w.naturalDisasters(c) }) {
				n++
			}
		}
		return float64(n)
	}
	open, laser, both := hits(false), hits(false, DefenseLaser), hits(true, DefenseLaser)
	if math.Abs(laser/open-0.5) > 0.2 || both > 0.15*open {
		t.Errorf("impacts of 2000 colonies: %g open, %g with a laser, %g with fortresses", open, laser, both)
	}

	// Flares hit red dwarf colonies unless the air is thick or the world has
	// a magnetic field.
	for _, tt := range []struct {
		name  string
		air   Atmosphere
		field bool
		hit   bool
	}{{"bare", AtmEarthlike, false, true}, {"thick air", AtmThick, false, false}, {"field", AtmEarthlike, true, false}} {
		w, c := disasterWorld()
		w.Systems = []System{{Star: StarSummary{Stage: MainSequence, Class: ClassM}}}
		w.Bodies[c.Body].Atmosphere, w.Bodies[c.Body].MagneticField = tt.air, tt.field
		for range 12 * 1000 {
			w.naturalDisasters(c)
		}
		if (c.FlareUntil == w.Time+flareTime) != tt.hit {
			t.Errorf("%s: flare damage until %v", tt.name, c.FlareUntil)
		}
	}

	// Supervolcanoes make life support harder for 3 years, on the surface.
	for _, typ := range []ColonyType{Surface, StandardHabitat} {
		w, c := disasterWorld()
		c.Type = typ
		for range 12 * 10000 {
			w.naturalDisasters(c)
		}
		if (c.VolcanoUntil == w.Time+volcanoYears*Year) != (typ == Surface) {
			t.Errorf("%v: volcanic winter until %v", typ, c.VolcanoUntil)
		}
	}
}

func TestKnowledgeDecay(t *testing.T) {
	w := testWorld()
	w.learn(TechFusionReactor)
	w.learn(TechAntimatterCatalysis)
	industry := w.Modifier(ModIndustry)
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
	if got := w.Modifier(ModIndustry); math.Abs(got-industry/1.3) > 1e-9 {
		t.Errorf("industry modifier %g after forgetting, want %g", got, industry/1.3)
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
