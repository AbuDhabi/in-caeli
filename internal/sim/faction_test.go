package sim

import (
	"math"
	"testing"
)

// sums reports whether targets t add up to 1 with none below 0.
func sums(t [NumJobs]float64) bool {
	sum := 0.0
	for _, v := range t {
		if v < 0 {
			return false
		}
		sum += v
	}
	return near(sum, 1)
}

// TestFactionLimits sets each target from 0 to 1 by hand under each faction.
func TestFactionLimits(t *testing.T) {
	for f := range NumFactions {
		w, c := bareColony(1e6)
		c.Faction, c.Decadence = f, 0.5 // indulgences are a big need
		w.startJobs(c)
		life, indulged := w.JobNeed(c, JobLifeSupport), w.JobNeed(c, JobIndulgences)
		for j := range NumJobs {
			for share := 0.0; share <= 1; share += 0.125 {
				w.startJobs(c)
				if err := applyNow(w, SetJobTarget{Job: j, Share: share}); err != nil {
					t.Fatal(err)
				}
				got := c.Target
				const slack = 1e-9
				var ok bool
				switch f {
				case Populists:
					ok = got[JobLifeSupport] >= life-slack && got[JobIndulgences] >= indulged-slack
				case Militarists:
					ok = got[JobIndulgences] <= indulged/2+slack
				case Moralists:
					ok = got[JobIndulgences] <= indulged+slack && got[JobResearch] <= got[JobLifeSupport]+slack
				case Hedonists:
					ok = near(got[JobLifeSupport], w.lifeShare(c)) && near(got[JobIndulgences], 1-w.lifeShare(c))
				case Luddites:
					ok = got[JobResearch] == 0
				case Technocrats:
					ok = got[JobResearch] >= max(got[JobIndulgences], got[JobIndustry], got[JobPatronage])-slack &&
						got[JobLifeSupport] <= max(w.lifeShare(c), got[JobResearch])+slack
				default: // no limits
					w.startJobs(c)
					ok = got == c.WithTarget(j, share)
				}
				if !ok || !sums(got) {
					t.Errorf("%v, %v set to %g: targets %v, needs %g and %g", f, j, share, got, life, indulged)
				}
			}
		}
	}
	// What a faction does not limit is left alone.
	w, c := bareColony(1e6)
	c.Faction = Militarists
	want := [NumJobs]float64{JobIndustry: 0.5, JobResearch: 0.5}
	if got := w.limited(c, want); got != want {
		t.Errorf("militarists change %v to %v", want, got)
	}
}

// TestLimitsFollowNeeds checks that a manual colony's targets are moved when
// a need passes them.
func TestLimitsFollowNeeds(t *testing.T) {
	w, c := bareColony(1e6)
	c.Allocation = Manual
	need := w.JobNeed(c, JobIndulgences)
	c.Target = w.TargetWith(c, JobIndulgences, need)
	c.Decadence = 0.5
	if now := w.JobNeed(c, JobIndulgences); now <= c.Target[JobIndulgences] {
		t.Fatal("the need did not grow")
	}
	w.moveWorkers(c)
	if !near(c.Target[JobIndulgences], w.JobNeed(c, JobIndulgences)) || !sums(c.Target) {
		t.Errorf("populists: targets %v, need %g", c.Target, w.JobNeed(c, JobIndulgences))
	}
	c.Faction = Militarists // as after a coup
	w.moveWorkers(c)
	if !near(c.Target[JobIndulgences], w.JobNeed(c, JobIndulgences)/2) || !sums(c.Target) {
		t.Errorf("militarists: targets %v, need %g", c.Target, w.JobNeed(c, JobIndulgences))
	}
}

// TestNeedsThatDoNotFit checks that populists put life support first.
func TestNeedsThatDoNotFit(t *testing.T) {
	w, c := bareColony(1e6)
	w.Bodies[0].Habitability, w.Bodies[0].Richness = 0, 0.1
	life, indulged := w.JobNeed(c, JobLifeSupport), w.JobNeed(c, JobIndulgences)
	if life >= 1 || life+indulged <= 1 {
		t.Fatalf("needs %g and %g fit", life, indulged)
	}
	for _, start := range [][NumJobs]float64{{JobIndustry: 1}, {JobIndulgences: 1}, {JobLifeSupport: 1}, {0.25, 0.25, 0.25, 0.25}} {
		got := w.limited(c, start)
		if !near(got[JobLifeSupport], life) || !near(got[JobIndulgences], 1-life) || !sums(got) {
			t.Errorf("from %v: %v, want life support %g and the rest indulgences", start, got, life)
		}
	}
	w.Bodies[0].Richness = 0 // nobody can make indulgences
	if got := w.AutoTarget(c); got[JobIndulgences] != 0 || !sums(got) {
		t.Errorf("without richness: %v", got)
	}
}

// TestFactionsAtHome checks automatic allocation and the stability it leads
// to on the home world under each faction.
func TestFactionsAtHome(t *testing.T) {
	for _, tt := range []struct {
		faction   Faction
		indulged  float64 // share of the need met
		stability float64
	}{{Populists, 1, 80}, {Militarists, 0.5, 60}, {Moralists, 1, 80}} {
		w := testWorld()
		w.SetStartFaction(tt.faction)
		c := &w.Colonies[0]
		if got := w.Met(c, JobIndulgences); !near(got, tt.indulged) || w.Met(c, JobLifeSupport) < 1 || !sums(c.Share) {
			t.Errorf("%v: indulgences met %g, life support %g", tt.faction, got, w.Met(c, JobLifeSupport))
		}
		if tt.faction == Moralists && !near(c.Share[JobResearch], c.Share[JobLifeSupport]) {
			t.Errorf("moralists: research %g, life support %g", c.Share[JobResearch], c.Share[JobLifeSupport])
		}
		if got := w.StabilityTarget(c); math.Abs(got-tt.stability) > 1e-9 {
			t.Errorf("%v: stability target %g, want %g", tt.faction, got, tt.stability)
		}
	}
}

// TestNewColonyFaction checks that colonies start with the faction of the
// central government, also after the capital moved.
func TestNewColonyFaction(t *testing.T) {
	w := solarWorld()
	w.SetStartFaction(Moralists)
	if err := applyNow(w, FoundColony{Ship: shipAtMars(w, ark)}); err != nil {
		t.Fatal(err)
	}
	if got := w.Colonies[1].Faction; got != Moralists {
		t.Errorf("the colony is ruled by %v", got)
	}
	w.Colonies[0].Faction, w.Colonies[1].Faction = Militarists, Militarists
	w.Colonies[0].Owner = 1
	w.addHabitat(StandardHabitat, 2, "test")
	if got := w.Colonies[2].Faction; w.Capital().ID != 1 || got != Moralists {
		t.Errorf("capital %d, the habitat is ruled by %v", w.Capital().ID, got)
	}
}

// TestResearchFirst checks how technocrats level the targets.
func TestResearchFirst(t *testing.T) {
	for _, tt := range []struct {
		name    string
		t, want [NumJobs]float64 // life support, indulgences, industry, research, patronage
	}{
		{"nothing above research", [NumJobs]float64{0.1, 0.2, 0.3, 0.4, 0}, [NumJobs]float64{0.1, 0.2, 0.3, 0.4, 0}},
		{"industry above it", [NumJobs]float64{0.1, 0.1, 0.6, 0.1, 0.1}, [NumJobs]float64{0.1, 0.1, 0.35, 0.35, 0.1}},
		{"two above it", [NumJobs]float64{0.1, 0.5, 0.4, 0, 0}, [NumJobs]float64{0.1, 0.3, 0.3, 0.3, 0}},
		{"needed life support stays", [NumJobs]float64{0.5, 0.1, 0.3, 0.1, 0}, [NumJobs]float64{0.5, 0.1, 0.2, 0.2, 0}},
		{"but not more", [NumJobs]float64{0.8, 0, 0, 0.2, 0}, [NumJobs]float64{0.5, 0, 0, 0.5, 0}},
		{"all workers in indulgences", [NumJobs]float64{0, 1, 0, 0, 0}, [NumJobs]float64{0, 0.5, 0, 0.5, 0}},
	} {
		got := researchFirst(tt.t, 0.5)
		for j := range NumJobs {
			if math.Abs(got[j]-tt.want[j]) > 1e-9 {
				t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
				break
			}
		}
		if researchFirst(got, 0.5) != got {
			t.Errorf("%s: %v changes when leveled again", tt.name, got)
		}
	}
}

// TestFactionLoyalty checks what makes worlds under each faction loyal, in the
// capital, where nothing else counts.
func TestFactionLoyalty(t *testing.T) {
	alien := func(relation float64, war bool) Polity {
		return Polity{Level: 6, Contact: Contacted, Systems: []SystemID{1}, Relation: relation, War: war}
	}
	for _, tt := range []struct {
		name    string
		faction Faction
		change  func(w *World, c *Colony)
		want    float64 // against 60
	}{
		{"wanted policy", Militarists, func(w *World, c *Colony) { w.learn(TechMilitaryDoctrine); w.Policies[PolicyNavy] = true }, 5},
		{"rejected policy", Populists, func(w *World, c *Colony) {
			w.learn(TechPlannedEconomy)
			w.Policies[PolicyFiveYearPlans] = true
		}, -5},
		{"wanted policy that is off", Militarists, func(w *World, c *Colony) { w.learn(TechMilitaryDoctrine) }, 0},
		{"nothing to demand", Transhumanists, nil, 0},
		{"two demands", Transhumanists, func(w *World, c *Colony) { w.learn(TechLongevity); w.learn(TechNegligibleSenescence) }, -10},
		{"one of two met", Transhumanists, func(w *World, c *Colony) {
			w.learn(TechLongevity)
			w.learn(TechNegligibleSenescence)
			w.Policies[PolicyAgeless] = true
		}, 0},
		{"unknown aliens", Xenophobes, func(w *World, c *Colony) { w.Polities = []Polity{{Level: 6, Systems: []SystemID{1}}} }, 0},
		{"hostile aliens", Xenophobes, func(w *World, c *Colony) { w.Polities = []Polity{alien(-50, false)} }, -5},
		{"friendly aliens", Xenophobes, func(w *World, c *Colony) { w.Polities = []Polity{alien(50, false)} }, -10},
		{"at war with them", Xenophobes, func(w *World, c *Colony) { w.Polities = []Polity{alien(50, true)} }, 0},
		{"humans who left", Xenophobes, func(w *World, c *Colony) {
			w.Polities = []Polity{{Level: -1, Contact: Contacted, Systems: []SystemID{1}}}
		}, 0},
		{"a protected biosphere", Xenophobes, func(w *World, c *Colony) { w.Surveys = []Survey{{Policy: BioProtect}} }, -5},
		{"many aliens", Xenophobes, func(w *World, c *Colony) {
			for range 9 {
				w.Polities = append(w.Polities, alien(0, false))
			}
		}, -40},
		{"others do not mind aliens", Hedonists, func(w *World, c *Colony) { w.Polities = []Polity{alien(50, false)} }, 0},
		{"lab and factory", Luddites, func(w *World, c *Colony) { only(c, AutomatedLab, AutomatedFactory, AutomatedMine) }, -20},
		{"uprights", Uprights, nil, 10},
		{"uprights with patronage", Uprights, func(w *World, c *Colony) { c.Share[JobPatronage] = 0.25; w.Bodies[0].Richness = 1 }, -20},
		{"automated mine and lab", Algocrats, func(w *World, c *Colony) { only(c, AutomatedLab, AutomatedMine) }, 10},
		{"AI ministers they want", Algocrats, func(w *World, c *Colony) { w.learn(TechAlgorithmicAdministration) }, -5},
	} {
		w, c := bareColony(1e6)
		c.Faction, w.Central.Faction = tt.faction, tt.faction
		c.Share[JobPatronage] = w.ExpectedPatronage(c)
		if tt.change != nil {
			tt.change(w, c)
		}
		if got := w.LoyaltyTarget(c) - loyaltyBase; !closeTo(got, tt.want) {
			t.Errorf("%s: %+g, want %+g: %v", tt.name, got, tt.want, w.LoyaltyBreakdown(c))
		}
	}
	w, c := bareColony(1e6)
	c.Faction, c.Loyalty, w.Central.Faction = Uprights, 0, Militarists
	c.GrudgeUntil = w.Time + grudgeTime
	if got := w.AutoTarget(c)[JobPatronage]; got != 0 {
		t.Errorf("automation pays uprights %g", got)
	}
}

// TestFactionsRise checks what brings each new faction up.
func TestFactionsRise(t *testing.T) {
	for _, tt := range []struct {
		f       Faction
		trigger func(w *World, c *Colony)
	}{
		{Transhumanists, func(w *World, c *Colony) { w.learn(TechMemeticEngineering) }},
		{Technocrats, func(w *World, c *Colony) { w.learn(TechPlannedEconomy) }},
		{Uprights, func(w *World, c *Colony) { w.learn(TechDigitalGovernment) }},
		{Algocrats, func(w *World, c *Colony) { w.learn(TechAlgorithmicAdministration) }},
		{Xenophobes, func(w *World, c *Colony) { w.detect(&Polity{Level: 5}, "test") }},
		{Xenophobes, func(w *World, c *Colony) { w.meet(&Polity{Level: 6}, "test") }},
		{Hedonists, func(w *World, c *Colony) {
			w.Bodies[c.Body].Habitability, c.Decadence = 100, 1
			w.startJobs(c)
			w.decay(c)
		}},
		{Luddites, func(w *World, c *Colony) { w.startUprising(c, &uprisingSources[0], 0.1) }},
	} {
		w := testWorld()
		for f := range NumFactions {
			if w.FactionRisen(f) != (f < BaseFactions) {
				t.Fatalf("%v at the start: %v", f, w.FactionRisen(f))
			}
		}
		tt.trigger(w, &w.Colonies[0])
		for f := BaseFactions; f < NumFactions; f++ {
			if w.FactionRisen(f) != (f == tt.f) {
				t.Errorf("after what brings up the %v, the %v exist: %v", tt.f, f, w.FactionRisen(f))
			}
		}
	}
	// Once there, they stay.
	w := testWorld()
	w.learn(TechDigitalGovernment)
	if w.forget(TechDigitalGovernment); !w.FactionRisen(Uprights) {
		t.Error("the uprights are gone with the technology")
	}
}

// TestAntimatterRaisesLuddites checks the other dangerous technology.
func TestAntimatterRaisesLuddites(t *testing.T) {
	w, c := bareColony(1e9)
	w.learn(TechAntimatterCatalysis)
	for range 12 * 20000 {
		if w.accidents(c); w.FactionRisen(Luddites) {
			if c.Population() == 1e9 {
				t.Error("nothing happened")
			}
			return
		}
	}
	t.Error("no accident in 20 000 years, or no luddites")
}
