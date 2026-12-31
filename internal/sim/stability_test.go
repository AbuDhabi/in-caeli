package sim

import (
	"math"
	"testing"
)

func TestStabilityBreakdown(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	sum := 0.0
	for _, p := range w.StabilityBreakdown(c) {
		sum += p.Value
	}
	if got := w.StabilityTarget(c); got != min(max(sum, 0), 100) {
		t.Errorf("target %g, breakdown sums to %g", got, sum)
	}
	c.Share[JobLifeSupport] = 0
	if w.StabilityTarget(c) >= sum {
		t.Error("famine does not lower stability")
	}
}

func TestUnrestStages(t *testing.T) {
	for _, tt := range []struct {
		stability float64
		want      UnrestStage
	}{{80, Calm}, {45, Strikes}, {30, Riots}, {15, Insurgency}, {5, Anarchy}} {
		if got := stageFor(tt.stability); got != tt.want {
			t.Errorf("stability %g: %v, want %v", tt.stability, got, tt.want)
		}
	}
	made := func(u UnrestStage) float64 {
		w, c := bareColony(1e8)
		c.Unrest = u
		return w.IndustryPoints(c)
	}
	calm := made(Calm)
	for u := Strikes; u < NumUnrestStages; u++ {
		if got := made(u); !near(got, calm*unrestOutput[u]) {
			t.Errorf("%v: industry %g, want %g", u, got, calm*unrestOutput[u])
		}
	}
	w := solarWorld()
	c := &w.Colonies[0]
	c.Unrest = Riots
	fell := 0
	for range 1000 {
		before := c.FacilityCount()
		w.riotDamage(c)
		fell += before - c.FacilityCount()
		c.Facilities = homeFacilities
	}
	if fell < 30 || fell > 70 {
		t.Errorf("riots destroyed a facility in %d of 1000 months, want about 50", fell)
	}
}

func TestSecessionAndLoss(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, ark)
	applyNow(w, FoundColony{Ship: id})
	mars := &w.Colonies[1]
	mars.Faction = Moralists
	w.secede(mars)
	if mars.Owner == 0 || len(w.Polities) != 1 {
		t.Fatal("colony did not secede")
	}
	if got := w.Polities[0].Faction; got != Moralists {
		t.Errorf("the new polity is ruled by %v", got)
	}
	if w.Apply(AddBuildItem{Colony: 1, Type: Shipyard}) == nil {
		t.Error("order to a seceded colony accepted")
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

func TestIndulgenceSurplus(t *testing.T) {
	w, c := bareColony(1e6)
	need := w.JobNeed(c, JobIndulgences)
	for met, want := range map[float64]float64{0.5: 0, 1: 0, 1.25: 5, 1.5: 10, 3: 10} {
		c.Share[JobIndulgences] = met * need
		if got := partOf(w, c, "indulgence surplus"); math.Abs(got-want) > 1e-9 {
			t.Errorf("indulgences met %g times: %g stability, want %g", met, got, want)
		}
	}
}

// TestUnrestSparesLifeSupport checks that unrest costs less life support than
// other output.
func TestUnrestSparesLifeSupport(t *testing.T) {
	w, c := bareColony(1e6)
	calm := w.Met(c, JobLifeSupport)
	for u, want := range []float64{1, 0.97, 0.95, 0.9, 0.85} {
		c.Unrest = UnrestStage(u)
		if got := w.Met(c, JobLifeSupport); !near(got, calm*want) {
			t.Errorf("%v: life support met %g, want %g", c.Unrest, got, calm*want)
		}
	}
}

func TestStabilityWord(t *testing.T) {
	for _, tt := range []struct {
		s    float64
		want string
	}{{100, "placid"}, {75, "placid"}, {74, "orderly"}, {50, "orderly"}, {49, "strikes"}, {34, "riots"}, {19, "insurgency"}, {9, "anarchy"}} {
		if got := StabilityWord(tt.s); got != tt.want {
			t.Errorf("%g: %s, want %s", tt.s, got, tt.want)
		}
	}
}

// What the player can still act on pauses the game; what is over does not.
func TestEventsPause(t *testing.T) {
	w := &World{}
	for _, k := range []EventKind{EventLifeSupport, EventOutOfSupplies, EventUnrest, EventSecession, EventContactLost, EventWar, EventCombat, EventUprising} {
		if !w.Pauses(k) {
			t.Errorf("%s does not pause", k.Key())
		}
	}
	for _, k := range []EventKind{EventDisaster, EventRegimeChange, EventContact, EventLifeFound, EventForgotten, EventWarNews} {
		if w.Pauses(k) {
			t.Errorf("%s pauses", k.Key())
		}
	}
}
