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
