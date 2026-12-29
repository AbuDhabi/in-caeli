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
		{"no patronage", 60, func(w *World, c *Colony) { c.Share[JobPatronage] = 0 }, 0.0124},
		{"generous patronage", 60, func(w *World, c *Colony) { c.Share[JobPatronage] = 0.16 }, 0.0076},
		{"all for patronage", 100, func(w *World, c *Colony) { c.Share[JobPatronage] = 1 }, 0.002},
		{"soon after the last", 0, func(w *World, c *Colony) { c.NextCoup = w.Time + 1 }, 0},
		{"ten years after it", 0, func(w *World, c *Colony) { c.NextCoup = w.Time }, 0.31},
	} {
		w, c := bareColony(1e6)
		c.Stability, w.Bodies[0].Richness = tt.stability, 1
		c.Share[JobPatronage] = w.ExpectedPatronage(c)
		if tt.change != nil {
			tt.change(w, c)
		}
		if got := w.coupChance(c, c.NextCoup); !closeTo(got, tt.want) {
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
		c.Stability, w.Bodies[0].Richness = tt.stability, 1
		c.Share[JobPatronage] = w.ExpectedPatronage(c)
		plain := w.coupOdds(c)
		only(c, Fortifications)
		if fort := w.coupOdds(c); !near(plain, tt.plain) || !near(fort, tt.fort) {
			t.Errorf("stability %g: %g, with fortifications %g; want %g and %g", tt.stability, plain, fort, tt.plain, tt.fort)
		}
	}
	w, c := bareColony(1e6)
	c.Stability, w.Bodies[0].Richness = 60, 1
	for share, want := range map[float64]float64{0: 0.51, 0.04: 0.45, 0.16: 0.39} { // -12, 0 and +12 loyalty
		if c.Share[JobPatronage] = share; !near(w.coupOdds(c), want) {
			t.Errorf("%g of the workers in patronage: %g, want %g", share, w.coupOdds(c), want)
		}
	}
}

func TestCoupWeights(t *testing.T) {
	w, c := bareColony(1e6)
	c.Faction = Moralists
	check := func(name string, want [NumFactions]float64) {
		t.Helper()
		got := w.coupWeights(c, c.Faction)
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

	// The others count once they exist.
	for _, tt := range []struct {
		f      Faction
		change func()
		want   float64 // 1 without the change
	}{
		{Transhumanists, func() { w.learn(TechLongevity); w.learn(TechArtificialWombs) }, 3},
		{Xenophobes, func() { w.Polities = []Polity{{Level: 5, Contact: Found, Systems: []SystemID{1}}} }, 1.5},
		{Hedonists, func() { c.Decadence = 1 }, 3},
		{Luddites, func() { only(c, AutomatedLab) }, 3},
		{Uprights, func() { c.Share[JobPatronage] = 0.2 }, 3},
		{Technocrats, func() { c.Share[JobResearch] = 0.5 }, 3},
		{Algocrats, func() { only(c, AutomatedMine, AutomatedFactory) }, 3},
	} {
		w, c = bareColony(1e6)
		c.Share[JobResearch], c.Share[JobPatronage] = 0, 0
		if w.coupWeights(c, c.Faction)[tt.f] != 0 {
			t.Errorf("%v attempt coups before they exist", tt.f)
		}
		w.raise(tt.f, "test")
		if got := w.coupWeights(c, c.Faction)[tt.f]; !near(got, 1) {
			t.Errorf("%v: weight %g without a reason", tt.f, got)
		}
		if tt.change(); !near(w.coupWeights(c, c.Faction)[tt.f], tt.want) {
			t.Errorf("%v: weight %g, want %g", tt.f, w.coupWeights(c, c.Faction)[tt.f], tt.want)
		}
	}
	w, c = bareColony(1e6)
	c.Faction, c.Decadence, c.Share[JobIndulgences] = Militarists, 0.5, 1

	// The draw follows the weights and never picks the faction in power.
	const n = 10000
	var drawn [NumFactions]int
	for range n {
		drawn[w.pretender(c, c.Faction)]++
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

// TestCentralCoup checks that a local coup in the capital and one in the
// central government are apart, and what each does to loyalty.
func TestCentralCoup(t *testing.T) {
	w, home, mars := loyaltyWorld()
	atHome, onMars := w.LoyaltyTarget(home), w.LoyaltyTarget(mars)
	check := func(name string, h, m float64) {
		t.Helper()
		if gh, gm := w.LoyaltyTarget(home), w.LoyaltyTarget(mars); !near(gh, atHome-h) || !near(gm, onMars-m) {
			t.Errorf("%s: loyalty at home %g, was %g; on Mars %g, was %g", name, gh, atHome, gm, onMars)
		}
	}
	w.coup(home, Moralists, true)
	if w.Ruling() != Populists || w.Central.NextCoup != 0 {
		t.Errorf("a local coup in the capital: %+v", w.Central)
	}
	check("a local coup in the capital", factionLoyalty, 0)
	home.NextCoup = 0
	w.centralCoup(Militarists, false)
	if w.Ruling() != Populists || partOf(w, home, "coup in the central government") != -coupShock || partOf(w, mars, "coup in the central government") != 0 {
		t.Errorf("a failed central coup: %+v, stability %v", w.Central, w.StabilityBreakdown(home))
	}
	w.centralCoup(Moralists, true)
	if w.Ruling() != Moralists || home.Faction != Moralists || mars.Faction != Populists || home.NextCoup != 0 {
		t.Errorf("a central coup: %+v", w.Central)
	}
	check("the same in the central government", 0, factionLoyalty)
}

// TestCentralCoupStep checks that central coups come as often as those of the
// capital would, and never by those in power.
func TestCentralCoupStep(t *testing.T) {
	w, c := bareColony(1e6)
	const years = 2000
	attempts, changes := 0, 0
	for range years * 12 {
		w.Time += Year / 12
		c.Stability, c.NextCoup = 0, w.Time+1 // no local ones
		before := w.Central
		w.coupStep()
		if w.Central.NextCoup != before.NextCoup {
			attempts++
			if w.Ruling() != before.Faction {
				changes++
			}
		}
	}
	if want := years / (10 + 1/0.31); math.Abs(float64(attempts)-want) > 0.15*want || math.Abs(float64(changes)/float64(attempts)-0.75) > 0.12 {
		t.Errorf("%d attempts and %d changes in %d years, want about %.0f attempts", attempts, changes, years, want)
	}
}

func TestLikelyCoup(t *testing.T) {
	w, c := bareColony(1e6)
	if got := w.LikelyCoup(c, c.Faction); got != Militarists {
		t.Errorf("content: %v", got)
	}
	if c.Decadence = 1; w.LikelyCoup(c, c.Faction) != Moralists {
		t.Errorf("decadent: %v", w.LikelyCoup(c, c.Faction))
	}
	c.Faction = Moralists
	if w.LikelyCoup(c, c.Faction) == Moralists {
		t.Error("those in power attempt a coup")
	}
}
