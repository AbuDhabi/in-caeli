package sim

import (
	"math"
	"testing"
)

func TestCoupChance(t *testing.T) {
	for _, tt := range []struct {
		name      string
		stability float64
		change    func(w *World, c *Colony)
		want      float64 // a year
	}{
		{"placid", 85, nil, 0.01},
		{"at 50", 50, nil, 0.01},
		{"anarchy", 0, nil, 0.31},
		{"riots", 30, nil, 0.13},
		{"surveillance", 0, func(w *World, c *Colony) { enact(t, w, PolicySurveillance) }, 0.155},
		{"surveillance and secure communications", 0, func(w *World, c *Colony) {
			enact(t, w, PolicySurveillance)
			enact(t, w, PolicySecureComms)
		}, 0.0775},
		{"machine uprising", 0, func(w *World, c *Colony) { c.Uprising = &Uprising{} }, 0},
		{"nobody left", 0, func(w *World, c *Colony) { c.Pops = nil }, 0},
		{"soon after the last", 0, func(w *World, c *Colony) { c.NextCoup = w.Time + 1 }, 0},
		{"ten years after it", 0, func(w *World, c *Colony) { c.NextCoup = w.Time }, 0.31},
	} {
		w, c := bareColony(1e6)
		c.Stability = tt.stability
		if tt.change != nil {
			tt.change(w, c)
		}
		if got := w.coupChance(c); !closeTo(got, tt.want) {
			t.Errorf("%s: %g a year, want %g", tt.name, got, tt.want)
		}
	}
}

func TestCoupOdds(t *testing.T) {
	for _, tt := range []struct {
		stability   float64
		plain, fort float64
	}{{50, 0.5, 0.4}, {80, 0.35, 0.25}, {100, 0.25, 0.15}, {20, 0.65, 0.55}, {0, 0.75, 0.65}} {
		w, c := bareColony(1e6)
		c.Stability = tt.stability
		plain := w.coupOdds(c)
		only(c, Fortifications)
		if fort := w.coupOdds(c); !near(plain, tt.plain) || !near(fort, tt.fort) {
			t.Errorf("stability %g: %g, with fortifications %g; want %g and %g", tt.stability, plain, fort, tt.plain, tt.fort)
		}
	}
}

func TestCoupWeights(t *testing.T) {
	w, c := bareColony(1e6)
	c.Faction = Moralists
	check := func(name string, want [NumFactions]float64) {
		t.Helper()
		got := w.coupWeights(c)
		for f := range NumFactions {
			if !closeTo(got[f], want[f]) {
				t.Errorf("%s: weights %v, want %v", name, got, want)
				return
			}
		}
	}
	check("content, at peace", [NumFactions]float64{Populists: 1, Militarists: 2})
	c.Share[JobIndulgences] = 0 // half of the living conditions
	check("no indulgences", [NumFactions]float64{Populists: 3, Militarists: 2})
	w.Polities = make([]Polity, 3)
	w.Polities[0].War, c.Blockaded = true, true
	check("a war and a blockade", [NumFactions]float64{Populists: 3, Militarists: 4})
	w.Polities[1].War, w.Polities[2].War = true, true
	check("three wars", [NumFactions]float64{Populists: 3, Militarists: 5})
	c.Faction, c.Decadence = Militarists, 0.5
	c.Share[JobIndulgences] = 1
	check("decadent", [NumFactions]float64{Populists: 1, Moralists: 3})

	// The draw follows the weights and never picks the faction in power.
	const n = 10000
	var drawn [NumFactions]int
	for range n {
		drawn[w.pretender(c)]++
	}
	if share := float64(drawn[Moralists]) / n; drawn[Militarists] != 0 || math.Abs(share-0.75) > 0.03 {
		t.Errorf("drawn %v", drawn)
	}
}

// TestCoup checks both outcomes, and the stability lost over two years.
func TestCoup(t *testing.T) {
	for _, succeeds := range []bool{true, false} {
		w, c := bareColony(1e6)
		c.Allocation, c.Decadence = Manual, 0.5
		c.Target = w.TargetWith(c, JobIndulgences, w.JobNeed(c, JobIndulgences))
		need := w.JobNeed(c, JobIndulgences)
		w.coup(c, Militarists, succeeds)

		faction, target := Populists, need
		if succeeds {
			faction, target = Militarists, need/2 // the new limits, at once
		}
		if c.Faction != faction || !near(c.Target[JobIndulgences], target) || !sums(c.Target) {
			t.Errorf("success %v: %v in power, targets %v, need %g", succeeds, c.Faction, c.Target, need)
		}
		if e := w.Events[len(w.Events)-1]; e.Kind != EventRegimeChange {
			t.Errorf("success %v: event %+v", succeeds, e)
		}
		for _, tt := range []struct {
			after Time
			want  float64
		}{{0, -20}, {Year, -10}, {2 * Year, 0}, {11 * Year, 0}} {
			w.Time = tt.after
			if got := partOf(w, c, "coup"); !closeTo(got, tt.want) {
				t.Errorf("success %v, after %d years: stability %g, want %g", succeeds, tt.after/Year, got, tt.want)
			}
		}
	}
	w, c := bareColony(1e6)
	if got := partOf(w, c, "coup"); got != 0 {
		t.Errorf("without any coup: stability %g", got)
	}
}

// TestCoupStep runs an unstable world for centuries: attempts come at least
// ten years apart, about as often as the chance says.
func TestCoupStep(t *testing.T) {
	w, c := bareColony(1e6)
	const years = 2000
	attempts, last := 0, Time(-coupPause)
	for range years * 12 {
		w.Time += Year / 12
		c.Stability = 0
		before := c.NextCoup
		w.coupStep()
		if c.NextCoup == before {
			continue
		}
		if w.Time-last < coupPause {
			t.Fatalf("attempts %d days apart", (w.Time-last)/Day)
		}
		attempts, last = attempts+1, w.Time
	}
	// Ten years of pause and then 1/0.31 years on average.
	if want := years / (10 + 1/0.31); math.Abs(float64(attempts)-want) > 0.15*want {
		t.Errorf("%d attempts in %d years, want about %.0f", attempts, years, want)
	}
}

// TestCoupInCapital checks the loyalty of a colony when the capital's faction
// leaves it and comes back.
func TestCoupInCapital(t *testing.T) {
	w, home, mars := loyaltyWorld()
	same := w.LoyaltyTarget(mars)
	mars.Loyalty = same
	w.coup(home, Moralists, true)
	if got := w.LoyaltyTarget(mars); !near(got, same-factionLoyalty) {
		t.Errorf("after a coup in the capital: target %g, was %g", got, same)
	}
	w.loyaltyStep()
	if mars.Loyalty >= same || home.Loyalty != 100 {
		t.Errorf("a month later: loyalty %g, was %g; the capital's %g", mars.Loyalty, same, home.Loyalty)
	}
	w.coup(mars, Moralists, true) // Mars follows
	if got := w.LoyaltyTarget(mars); !near(got, same) {
		t.Errorf("after the same coup on Mars: target %g, want %g", got, same)
	}
	if w.Ruling() != Moralists {
		t.Errorf("the capital is ruled by %v", w.Ruling())
	}
}

func TestLikelyCoup(t *testing.T) {
	w, c := bareColony(1e6)
	if got := w.LikelyCoup(c); got != Militarists {
		t.Errorf("content: %v", got)
	}
	if c.Decadence = 1; w.LikelyCoup(c) != Moralists {
		t.Errorf("decadent: %v", w.LikelyCoup(c))
	}
	c.Faction = Moralists
	if w.LikelyCoup(c) == Moralists {
		t.Error("those in power attempt a coup")
	}
}
