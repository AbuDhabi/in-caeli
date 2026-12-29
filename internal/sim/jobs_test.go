package sim

import (
	"math"
	"testing"
)

// testWorld returns a world with one Earth-like body and the home colony.
func testWorld() *World {
	w := &World{Home: 0, Bodies: []Body{{
		ID: 0, Name: "Terra", Kind: KindRocky, Parent: NoBody, Habitability: 95,
		Atmosphere: AtmEarthlike, Pressure: StandardAtmosphere, Hydrosphere: HydroOceans, Water: 0.71,
		Mass: EarthMass, Radius: EarthRadius, Temperature: 288, Oxygen: 1, MagneticField: true,
		Richness: 1,
	}}}
	w.FoundHomeColony()
	return w
}

// bareColony returns a world with one colony of the given population and
// facilities on an Earth-like body of richness 0.5, its workers where
// automation wants them.
func bareColony(pop int64, fs ...FacilityType) (*World, *Colony) {
	w := &World{Bodies: []Body{{Kind: KindRocky, Parent: NoBody, Habitability: 95, Richness: 0.5,
		Atmosphere: AtmEarthlike, Pressure: StandardAtmosphere, Hydrosphere: HydroOceans, Water: 0.71,
		Mass: EarthMass, Radius: EarthRadius, Temperature: 288, Oxygen: 1, MagneticField: true}}}
	c := Colony{Name: "c", Pops: []Pop{{Species: "human", Size: pop}}, Milestone: milestoneBelow(pop), Stability: 50}
	only(&c, fs...)
	w.Colonies = []Colony{c}
	w.startJobs(&w.Colonies[0])
	return w, &w.Colonies[0]
}

// only gives c the facilities fs and no others.
func only(c *Colony, fs ...FacilityType) {
	c.Facilities = [NumFacilityTypes]bool{}
	for _, f := range fs {
		c.Facilities[f] = true
	}
}

func near(got, want float64) bool { return math.Abs(got-want) <= 1e-9*math.Abs(want) }

// TestJobNeeds checks the needs of docs/design/economy.md#life-support and
// #indulgences for the places in its table, and that what is out of reach
// is infinite.
func TestJobNeeds(t *testing.T) {
	for _, tt := range []struct {
		name            string
		typ             ColonyType
		habitability    int
		richness        float64
		decadence       float64
		life, indulgent float64 // shares of the workers
	}{
		{"home", Surface, 90, 1, 0, 0.115, 0.04},
		{"home, some decadence", Surface, 90, 1, 0.1, 0.115, 0.08},
		{"half habitable", Surface, 50, 1, 0, 0.375, 0.04},
		{"Mars", Surface, 0, 1, 0, 0.70, 0.04},
		{"icy moon", Surface, 0, 0.5, 0, 0.85, 0.08},
		{"habitat at a rocky world", StandardHabitat, 90, 1, 0, 0.85, 0.08},
		{"habitat at an icy world", StandardHabitat, 0, 0.5, 0, 0.925, 0.16},
		{"open space", StandardHabitat, 0, 0, 0, 1, math.Inf(1)},
	} {
		w, c := bareColony(1e6)
		w.Bodies[0].Habitability, w.Bodies[0].Richness = tt.habitability, tt.richness
		c.Type, c.Decadence = tt.typ, tt.decadence
		if got := w.JobNeed(c, JobLifeSupport); math.Abs(got-tt.life) > 1e-9 {
			t.Errorf("%s: life support needs %g of the workers, want %g", tt.name, got, tt.life)
		}
		if got := w.JobNeed(c, JobIndulgences); got != tt.indulgent && math.Abs(got-tt.indulgent) > 1e-9 {
			t.Errorf("%s: indulgences need %g of the workers, want %g", tt.name, got, tt.indulgent)
		}
	}
}

// TestLifeSupportMet checks what life support below and above the need does
// to a population.
func TestLifeSupportMet(t *testing.T) {
	grown := func(met float64) float64 {
		w, c := bareColony(1e9)
		c.Share[JobLifeSupport] = met * w.JobNeed(c, JobLifeSupport)
		if got := w.Met(c, JobLifeSupport); !near(got, met) {
			t.Fatalf("met %g, want %g", got, met)
		}
		w.grow(c)
		return float64(c.Population()) - 1e9
	}
	even := grown(1)
	if even <= 0 {
		t.Errorf("met in full: population changed by %g", even)
	}
	if got, want := even-grown(0.5), 1e9*starveRate*0.5/12; math.Abs(got-want) > 2 {
		t.Errorf("half met: %g more deaths, want %g", got, want)
	}
	births := even + 1e9*deathRate/12
	if got, want := (grown(1.1)-even)/births, 0.05; math.Abs(got-want) > 1e-6 {
		t.Errorf("a surplus of 10%% adds %g to births, want %g", got, want)
	}
	if got, want := (grown(3)-even)/births, 0.1; math.Abs(got-want) > 1e-6 {
		t.Errorf("a great surplus adds %g to births, want %g", got, want)
	}
}

// TestIndulgencesMet checks what indulgences below and above the need do to
// decadence and stability.
func TestIndulgencesMet(t *testing.T) {
	yearly := func(met float64) (decadence, stability float64) {
		w, c := bareColony(1e9)
		w.Bodies[0].Habitability = 100
		c.Decadence = 0.5
		c.Share[JobLifeSupport] = w.JobNeed(c, JobLifeSupport)
		c.Share[JobIndulgences] = met * w.JobNeed(c, JobIndulgences)
		target := 0.0
		for _, p := range w.StabilityBreakdown(c) {
			target += p.Value
		}
		w.decay(c)
		return (c.Decadence - 0.5) * 12, target
	}
	d1, s1 := yearly(1)
	for _, tt := range []struct{ met, decadence, stability float64 }{
		{0.5, 0.01 - 0.02, s1 - livingWeight*0.25},
		{1, 0.01, s1},
		{1.25, 0.03, s1 + 5},
		{1.5, 0.05, s1 + 10},
		{3, 0.05, s1 + 10},
	} {
		d, s := yearly(tt.met)
		if math.Abs(d-tt.decadence) > 1e-9 || math.Abs(s-tt.stability) > 1e-9 {
			t.Errorf("met %g: decadence %+g a year, stability target %g; want %+g and %g", tt.met, d, s, tt.decadence, tt.stability)
		}
	}
	if d1 <= 0 {
		t.Errorf("decadence %+g a year with the need just met, want a rise", d1)
	}
}

// TestPointsSquareRoot checks industry and research points: the square root
// of the workers, times richness.
func TestPointsSquareRoot(t *testing.T) {
	w, c := bareColony(1e6)
	c.Share = [NumJobs]float64{JobIndustry: 0.5, JobResearch: 0.5}
	if got, want := w.IndustryPoints(c), 0.5*math.Sqrt(200); !near(got, want) {
		t.Errorf("1 million people: %g industry points, want %g", got, want)
	}
	if got, want := w.ResearchPoints(c), 2*w.IndustryPoints(c); !near(got, want) {
		t.Errorf("%g research points, want %g", got, want)
	}
	before := w.IndustryPoints(c)
	c.Pops[0].Size *= 4
	if got := w.IndustryPoints(c); !near(got, 2*before) {
		t.Errorf("4 times the people make %g times the points, want 2", got/before)
	}
	w.Bodies[0].Richness = 1.5
	if got := w.IndustryPoints(c); !near(got, 6*before) {
		t.Errorf("3 times the richness makes %g times the points, want 3", got/before/2)
	}
}

// TestJobsWithoutPeople checks an empty colony makes nothing and nothing in
// it turns to NaN.
func TestJobsWithoutPeople(t *testing.T) {
	w, c := bareColony(0)
	for range 40 * 24 {
		w.Tick()
	}
	if got := w.IndustryPoints(c); got != 0 {
		t.Errorf("nobody makes %g industry points", got)
	}
	if math.IsNaN(c.Decadence) || math.IsNaN(c.Stability) || c.Failing {
		t.Errorf("empty colony: %+v", c)
	}
}

// TestOpenSpace checks a habitat in open space, where richness is 0: it
// spends every worker on life support and makes nothing.
func TestOpenSpace(t *testing.T) {
	w, c := bareColony(1e6)
	c.Type, w.Bodies[0].Richness = StandardHabitat, 0
	w.startJobs(c)
	if want := [NumJobs]float64{JobLifeSupport: 1}; c.Target != want {
		t.Errorf("targets %v, want %v", c.Target, want)
	}
	c.Share = [NumJobs]float64{0.25, 0.25, 0.25, 0.25}
	if i, r, m := w.IndustryPoints(c), w.ResearchPoints(c), w.Met(c, JobIndulgences); i != 0 || r != 0 || m != 0 {
		t.Errorf("industry %g, research %g, indulgences met %g, want 0", i, r, m)
	}
}

func TestLaborSpeed(t *testing.T) {
	for _, tt := range []struct {
		faction   Faction
		stability float64
		want      float64
	}{
		{Moralists, 50, 0.008},
		{Moralists, 0, 0.001},
		{Moralists, 100, 0.015},
		{Militarists, 50, 0.01},
		{Populists, 50, 0.006},
		{Populists, 100, 0.01125},
	} {
		w := testWorld()
		c := &w.Colonies[0]
		c.Faction, c.Stability = tt.faction, tt.stability
		if got := w.LaborSpeed(c); !near(got, tt.want) {
			t.Errorf("%v at stability %g: %g a month, want %g", tt.faction, tt.stability, got, tt.want)
		}
	}
	w := testWorld()
	before := w.LaborSpeed(&w.Colonies[0])
	w.learn(TechLogisticsOptimization)
	if got := w.LaborSpeed(&w.Colonies[0]); !near(got, 1.25*before) {
		t.Errorf("logistics optimization: %g, want %g", got, 1.25*before)
	}
}

func TestMoveWorkers(t *testing.T) {
	w, c := bareColony(1e6)
	c.Allocation, c.Stability = Manual, 100
	c.Share = [NumJobs]float64{0.4, 0.1, 0.5, 0}
	c.Target = [NumJobs]float64{0.4, 0.1, 0.3, 0.2}
	w.moveWorkers(c)
	if want := 0.01125; math.Abs(c.Share[JobResearch]-want) > 1e-9 || math.Abs(c.Share[JobIndustry]-0.48875) > 1e-9 {
		t.Errorf("after a month %v, want research %g", c.Share, want)
	}
	for range 39 {
		w.moveWorkers(c)
	}
	for j := range NumJobs {
		if math.Abs(c.Share[j]-c.Target[j]) > 1e-9 {
			t.Errorf("after 40 months %v, want %v", c.Share, c.Target)
			break
		}
	}
}

// TestObeyed checks that the workers follow the targets as far as the world is
// stable, and else see to what they need (human).
func TestObeyed(t *testing.T) {
	for _, tt := range []struct{ stability, targets float64 }{{100, 1}, {75, 0.75}, {50, 0.5}, {0, 0}} {
		w, c := bareColony(1e6)
		c.Allocation, c.Faction = Manual, Militarists
		life, fun := w.JobNeed(c, JobLifeSupport), w.JobNeed(c, JobIndulgences)
		c.Target = [NumJobs]float64{life / 2, 0, (1 - life/2) * 3 / 4, (1 - life/2) / 4}
		c.Stability = tt.stability
		got := w.Obeyed(c)
		if !near(got[JobLifeSupport], life*(1-tt.targets/2)) || !near(got[JobIndulgences], fun*(1-tt.targets)) ||
			!near(got[JobIndustry], 3*got[JobResearch]) || !sums(got) {
			t.Errorf("stability %g: %v with needs %g and %g, targets %v", tt.stability, got, life, fun, c.Target)
		}
		for range 2000 {
			w.moveWorkers(c)
		}
		for j := range NumJobs {
			if math.Abs(c.Share[j]-got[j]) > 1e-9 {
				t.Errorf("stability %g: ends at %v, want %v", tt.stability, c.Share, got)
				break
			}
		}
	}
}

// TestNeedsFirst checks that in anarchy workers still leave for a need that is
// not covered at full speed, while other jobs hardly change.
func TestNeedsFirst(t *testing.T) {
	w, c := bareColony(1e6)
	c.Allocation, c.Faction, c.Stability = Manual, Moralists, 0
	life, fun := w.JobNeed(c, JobLifeSupport), w.JobNeed(c, JobIndulgences)
	left := 1 - life - fun
	c.Target = [NumJobs]float64{life, fun, 0, left}
	c.Share = [NumJobs]float64{life - 0.05, fun, left + 0.05, 0}
	w.moveWorkers(c)
	if got := c.Share[JobLifeSupport] - (life - 0.05); !near(got, laborFast) {
		t.Errorf("life support gains %g a month, want %g", got, laborFast)
	}
	if got := c.Share[JobResearch]; !near(got, laborSlow) || !sums(c.Share) {
		t.Errorf("research gains %g a month, want %g; shares %v", got, laborSlow, c.Share)
	}
}

func TestAutoTarget(t *testing.T) {
	w, c := bareColony(1e6)
	c.IndustryWeight, c.ResearchWeight = 3, 1
	c.Stability = 100 // no patronage expected
	got := w.AutoTarget(c)
	left := 1 - got[JobLifeSupport] - got[JobIndulgences]
	if !near(got[JobLifeSupport], targetMargin*w.JobNeed(c, JobLifeSupport)) || !near(got[JobIndulgences], w.JobNeed(c, JobIndulgences)) ||
		!near(got[JobIndustry], left*3/4) || !near(got[JobResearch], left/4) {
		t.Errorf("targets %v", got)
	}
}

func TestAllocationCommands(t *testing.T) {
	w, c := bareColony(1e6)
	c.Faction = Militarists // limit nothing here but indulgences, to 4%
	w.startJobs(c)
	sum := func() (s float64) {
		for _, v := range c.Target {
			s += v
		}
		return s
	}
	ratio := c.Target[JobIndulgences] / c.Target[JobIndustry]
	if err := applyNow(w, SetJobTarget{Job: JobResearch, Share: 0.7}); err != nil {
		t.Fatal(err)
	}
	if c.Allocation != Manual || c.Target[JobResearch] != 0.7 || !near(sum(), 1) || !near(c.Target[JobIndulgences]/c.Target[JobIndustry], ratio) {
		t.Errorf("mode %v, targets %v", c.Allocation, c.Target)
	}
	for _, share := range []float64{1, 0} { // from nothing in the other jobs
		if err := applyNow(w, SetJobTarget{Job: JobResearch, Share: share}); err != nil || !near(sum(), 1) {
			t.Errorf("research %g: %v, targets %v", share, err, c.Target)
		}
	}
	c.Target, c.Locked = [NumJobs]float64{0.4, 0.02, 0.38, 0.2}, [NumJobs]bool{JobLifeSupport: true}
	if err := applyNow(w, SetJobTarget{Job: JobResearch, Share: 0.4}); err != nil || c.Target[JobLifeSupport] != 0.4 || !near(c.Target[JobIndulgences], 0.01) || !near(c.Target[JobIndustry], 0.19) {
		t.Errorf("life support locked: %v, targets %v", err, c.Target)
	}
	if err := applyNow(w, SetJobTarget{Job: JobResearch, Share: 1}); err != nil || !near(c.Target[JobResearch], 0.6) || !near(sum(), 1) {
		t.Errorf("more than the lock leaves: %v, targets %v", err, c.Target)
	}
	if applyNow(w, SetJobTarget{Job: JobLifeSupport, Share: 0.5}) == nil {
		t.Error("locked target changed")
	}
	if err := applyNow(w, LockJob{Job: JobLifeSupport}); err != nil || c.Locked[JobLifeSupport] {
		t.Errorf("unlock: %v", err)
	}
	if err := applyNow(w, AcceptAllocation{}); err != nil || c.Target != w.AutoTarget(c) || c.Allocation != Manual {
		t.Errorf("accept: %v, targets %v, mode %v", err, c.Target, c.Allocation)
	}
	if err := applyNow(w, SetAllocationMode{Mode: Automatic}); err != nil || c.Allocation != Automatic {
		t.Errorf("automatic: %v, mode %v", err, c.Allocation)
	}
	if err := applyNow(w, SetJobWeights{Industry: 2}); err != nil || c.IndustryWeight != 2 || c.ResearchWeight != 0 {
		t.Errorf("weights: %v, %g and %g", err, c.IndustryWeight, c.ResearchWeight)
	}
	for _, cmd := range []Command{SetJobTarget{Share: 1.1}, SetJobTarget{Share: math.NaN()}, SetJobTarget{Job: NumJobs}, SetJobTarget{Colony: 7},
		SetJobWeights{Industry: -1}, SetAllocationMode{Mode: numAutoModes}} {
		if applyNow(w, cmd) == nil {
			t.Errorf("%#v accepted", cmd)
		}
	}
}

func TestDisasterEffectsOnJobs(t *testing.T) {
	w, c := bareColony(1e6)
	need, industry, indulged := w.JobNeed(c, JobLifeSupport), w.IndustryPoints(c), w.Met(c, JobIndulgences)
	c.VolcanoUntil, c.FlareUntil = Year, Year
	if got := w.JobNeed(c, JobLifeSupport); !near(got, need+volcanoNeed) {
		t.Errorf("volcanic winter: life support needs %g, want %g", got, need+volcanoNeed)
	}
	if got := w.IndustryPoints(c); !near(got, industry/2) {
		t.Errorf("after a flare %g industry points, want %g", got, industry/2)
	}
	if got := w.Met(c, JobIndulgences); got != indulged {
		t.Errorf("after a flare indulgences met %g, want %g", got, indulged)
	}
	w.learn(TechPrecisionFermentation)
	if got := w.JobNeed(c, JobLifeSupport); !near(got, need/1.1) {
		t.Errorf("volcanic winter with precision fermentation: life support needs %g, want %g", got, need/1.1)
	}
	w.forget(TechPrecisionFermentation)
	w.Time = 2 * Year
	if w.JobNeed(c, JobLifeSupport) != need || w.IndustryPoints(c) != industry {
		t.Error("the effects do not end")
	}
}

func TestLifeSupportEventOnce(t *testing.T) {
	w, c := bareColony(1e9)
	c.Share = [NumJobs]float64{JobIndustry: 1}
	for range 3 {
		w.checkLifeSupport(c)
	}
	n := 0
	for _, e := range w.Events {
		if e.Kind == EventLifeSupport {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d life support events over 3 days, want 1", n)
	}
}

func TestPopulationNeverNegative(t *testing.T) {
	w, c := bareColony(3)
	c.Share = [NumJobs]float64{JobIndustry: 1}
	for range 1000 {
		w.grow(c)
		if c.Population() < 0 {
			t.Fatal("population below zero")
		}
	}
	if c.Population() != 0 {
		t.Errorf("%d people live without life support", c.Population())
	}
}

// TestHomeCentury checks that the home world keeps its people and stays
// calm for 100 years with everything automatic.
func TestHomeCentury(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	w := testWorld()
	c := &w.Colonies[0]
	start, low := c.Population(), 100.0
	for range 100 {
		for range Year / Hour {
			w.Tick()
		}
		c = &w.Colonies[0]
		low = min(low, c.Stability)
		if c.Failing {
			t.Fatalf("%v: life support fails", w.Time)
		}
	}
	if r := float64(c.Population()) / float64(start); r < 0.8 || r > 2 {
		t.Errorf("after 100 years the population is %.2f times the start, want 0.8 to 2", r)
	}
	if low < 50 {
		t.Errorf("stability fell to %.0f, want 50 or more", low)
	}
	t.Logf("population %d, stability %.0f (lowest %.0f), decadence %.2f, industry %.0f, research %.0f, facilities %v",
		c.Population(), c.Stability, low, c.Decadence, w.IndustryPoints(c), w.ResearchPoints(c), c.Facilities)
}

func BenchmarkTickLargeWorld(b *testing.B) {
	w := testWorld()
	for range 200 {
		c := w.Colonies[0]
		c.ID = ColonyID(len(w.Colonies))
		w.Colonies = append(w.Colonies, c)
	}
	for b.Loop() {
		w.Tick()
	}
}
