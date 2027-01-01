package sim

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

// uprisingWorld has a home of a billion people with an automated lab and
// all facilities but the factory.
func uprisingWorld(seed uint64) (*World, *Colony) {
	w := testWorld()
	w.Seed, w.rng = seed, nil
	w.learn(TechStrongAI)
	c := &w.Colonies[0]
	c.Pops[0].Size = 1e9
	only(c, append(safe, AutomatedLab)...)
	w.startJobs(c)
	return w, c
}

// lab is the source of uprisings in automated labs.
var lab = &uprisingSources[0]

// fight runs the uprising at c to its end and returns its days.
func fight(t *testing.T, w *World, c *Colony) int {
	t.Helper()
	for d := range 3000 {
		if !w.uprisingStep(c) {
			return d
		}
	}
	t.Fatal("the uprising never ended")
	return 0
}

func TestAutomatedLabsRise(t *testing.T) {
	for seed := range uint64(30) {
		w, c := uprisingWorld(seed)
		if !strike(c, 100000, func() { w.accidents(c) }) {
			t.Fatal("no accident")
		}
		if c.Population() == 0 {
			t.Fatal("the uprising ended the world at once")
		}
		u := c.Uprising
		if u == nil {
			t.Fatal("an accident without an uprising")
		}
		if u.Source != AutomatedLab || u.Machines <= 0 || u.Held <= 0 || u.Held >= 1 {
			t.Errorf("uprising %+v", *u)
		}
		if strike(c, 1000, func() { w.accidents(c) }) {
			t.Error("an accident during an uprising")
		}
	}
}

func TestUprisingWon(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, lab, 0.2)
	if c.Uprising.Held < 0.03 {
		t.Errorf("held %g at the start", c.Uprising.Held)
	}
	made := w.IndustryPoints(c)
	u := c.Uprising
	c.Uprising = nil
	full := w.IndustryPoints(c)
	c.Uprising = u
	if made >= full {
		t.Error("what the machines hold still works for us")
	}
	fight(t, w, c)
	if c.Uprising != nil || c.Machines > 0 || c.Owner != 0 || c.Population() < 5e8 {
		t.Errorf("weak uprising: owner %d, %d people", c.Owner, c.Population())
	}
}

// TestTechnologyArmsBothSides checks that military technology does not
// change who holds what at the start.
func TestTechnologyArmsBothSides(t *testing.T) {
	held := func(techs bool) float64 {
		w, c := uprisingWorld(1)
		for i := range Techs {
			if techs && Techs[i].Field == Military {
				w.Research.Known[i] = true
			}
		}
		w.startUprising(c, lab, 0.5)
		return c.Uprising.Held
	}
	if before, after := held(false), held(true); math.Abs(after-before) > 1e-9*before {
		t.Errorf("machines hold %g without military technology, %g with all of it", before, after)
	}
}

func TestUprisingLowersDecadence(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, lab, 0.8)
	c.Decadence = 1
	for range 6 {
		w.uprisingStep(c)
	}
	if want := 1 - 6*decadenceBattle; math.Abs(c.Decadence-want) > 1e-9*want {
		t.Errorf("decadence %g after 6 days, want %g", c.Decadence, want)
	}
}

func TestMachinesWin(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, lab, 1)
	c.Uprising.Machines = 1e8
	fight(t, w, c)
	if c.Machines == 0 || c.Owner == 0 || c.Population() != 0 || c.FacilityCount() == 0 {
		t.Fatalf("overwhelming uprising: machines %v, owner %d, %d people, %d facilities", c.Machines, c.Owner, c.Population(), c.FacilityCount())
	}
	p := w.polity(c.Owner)
	if !p.War || w.Wars() != 1 {
		t.Error("the machines are not at war with us")
	}
	w.Research.Known[TechInterstellarLaw] = true
	if err := (OfferPeace{Polity: p.ID}).apply(w); err == nil {
		t.Error("the machines made peace")
	}
	for range 12 {
		w.civStep()
		w.warStep()
	}
	if !w.polity(c.Owner).War {
		t.Error("the war with the machines ended by itself")
	}
	if g := w.Garrison(c); g != c.Machines {
		t.Errorf("garrison %g of %g machines", g, c.Machines)
	}

	// Troops take the world back.
	w.Ships = []Ship{{ID: 1, Body: c.Body, Marines: 1e9, HP: 1, Stats: ClassStats{Troops: 1e9}}}
	for range 60 {
		w.groundStep()
	}
	if c.Owner != 0 || c.Machines > 0 || w.Wars() != 0 {
		t.Errorf("not retaken: owner %d, machines %v, %d wars", c.Owner, c.Machines, w.Wars())
	}
}

func TestNothingLeft(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, lab, 1)
	only(c)
	c.Uprising.Machines = 1e8
	fight(t, w, c)
	if c.Owner != 0 || c.Machines > 0 || c.Population() != 0 || c.FacilityCount() != 0 {
		t.Errorf("owner %d, machines %v, %d people, %d facilities", c.Owner, c.Machines, c.Population(), c.FacilityCount())
	}
	w.checkLoss()
	if w.Lost == nil {
		t.Error("no people left, but the game goes on")
	}
}

// TestUprisingTools checks that each means against an uprising weakens the
// machines after 10 days, against doing nothing.
func TestUprisingTools(t *testing.T) {
	run := func(edit func(w *World, c *Colony)) (machines float64, w *World, c *Colony) {
		w, c = uprisingWorld(1)
		w.startUprising(c, lab, 0.8)
		edit(w, c)
		for range 10 {
			w.uprisingStep(c)
		}
		return c.Uprising.Machines, w, c
	}
	base, _, _ := run(func(*World, *Colony) {})

	got, _, _ := run(func(w *World, c *Colony) {
		if err := w.Apply(SetShutdown{Colony: c.ID, On: true}); err != nil {
			t.Fatal(err)
		}
	})
	if got >= base {
		t.Errorf("shutdown: %g machines, %g without", got, base)
	}

	got, w, _ := run(func(w *World, c *Colony) {
		w.Ships = []Ship{{ID: 1, Body: c.Body, Marines: 1e5, HP: 1, Stats: ClassStats{Troops: 1e5}}}
	})
	if got >= base || w.Ships[0].Marines >= 1e5 {
		t.Errorf("troops: %g machines, %g without; %g troops left", got, base, w.Ships[0].Marines)
	}

	got, w, c := run(func(w *World, c *Colony) {
		w.learn(TechKineticBombardment)
		w.Ships = []Ship{{ID: 1, Body: c.Body, Bombs: BombardAll, HP: 1, Stats: ClassStats{Attack: 500}}}
	})
	if got >= base {
		t.Errorf("bombardment: %g machines, %g without", got, base)
	}
	c.Uprising.Machines, c.Uprising.Held = 1e6, 0
	before := c.Population()
	w.uprisingStep(c)
	if dead := before - c.Population(); dead < bombardCivilians*1000 {
		t.Errorf("bombardment killed %d people in a day", dead)
	}
}

// TestUprisingFromWorkers checks that the machines come from the workers of
// their job, and that what they hold makes nothing.
func TestUprisingFromWorkers(t *testing.T) {
	for i, perMillion := range []float64{2400, 3500} {
		w, c := uprisingWorld(1)
		s := &uprisingSources[i]
		c.Share[s.Job] = 0.5
		if got, want := w.strongest(c, s), w.PlayerFactor()*perMillion*w.Workers(c)*0.5/1e6; !near(got, want) {
			t.Errorf("%v: strongest opening %g, want %g", s.Facility, got, want)
		}
		c.Share = [NumJobs]float64{} // nobody there: a tenth of the garrison
		if got, want := w.strongest(c, s), w.PlayerFactor()*w.fullMilitia(c)/10; !near(got, want) {
			t.Errorf("%v without workers: strongest opening %g, want %g", s.Facility, got, want)
		}
	}
	w, c := uprisingWorld(1)
	before := [NumJobs]float64{}
	for j := range NumJobs {
		before[j] = w.output(c, j)
	}
	c.Uprising = &Uprising{Source: AutomatedLab, Machines: 1, Held: 0.4}
	for j := range NumJobs {
		if got := w.output(c, j); !near(got, 0.6*before[j]) {
			t.Errorf("%v with 40%% held: output %g, was %g", j, got, before[j])
		}
	}
}

func TestShutdownClosesSource(t *testing.T) {
	w, c := uprisingWorld(1)
	if err := w.Apply(SetShutdown{Colony: c.ID, On: true}); err == nil {
		t.Error("shutdown without an uprising")
	}
	w.startUprising(c, lab, 0.1)
	c.Uprising.Shutdown = true
	if w.ResearchPoints(c) != 0 {
		t.Error("the shut down job still works")
	}
	if w.IndustryPoints(c) == 0 {
		t.Error("industry shut down too")
	}
}

func TestSaveUprising(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, lab, 0.5)
	var b bytes.Buffer
	if err := w.Save(&b); err != nil {
		t.Fatal(err)
	}
	v, err := Load(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if u := v.Colonies[0].Uprising; u == nil || *u != *c.Uprising {
		t.Errorf("loaded %+v, saved %+v", u, c.Uprising)
	}
}
