package sim

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

// uprisingWorld has a home of a billion people with 100 working labs.
func uprisingWorld(seed uint64) (*World, *Colony) {
	w := testWorld()
	w.Seed, w.rng = seed, nil
	w.learn(TechStrongAI)
	c := &w.Colonies[0]
	c.Pops[0].Size = 1e9
	c.Facilities = nil
	c.addFacilities(Factory, Components, 100)
	c.addFacilities(ResearchLab, 0, 100)
	staff(c)
	return w, c
}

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

func TestSevereAccidentsRise(t *testing.T) {
	rose := 0
	for seed := range uint64(300) {
		w, c := uprisingWorld(seed)
		c.addFacilities(ResearchLab, 0, 9900)
		if !strike(c, 100000, func() { w.accidents(c) }) {
			t.Fatal("no accident")
		}
		if c.Population() == 0 {
			t.Fatal("strong AI ended the world at once")
		}
		if u := c.Uprising; u != nil {
			rose++
			if u.Source != ResearchLab || u.Machines <= 0 || u.Held <= 0 || u.Held >= 1 {
				t.Errorf("uprising %+v", *u)
			}
			if strike(c, 1000, func() { w.accidents(c) }) {
				t.Error("an accident during an uprising")
			}
		}
	}
	if rose < 3 || rose > 40 {
		t.Errorf("%d uprisings in 300 accidents, want about 15", rose)
	}
}

func TestUprisingWon(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, TechStrongAI, ResearchLab, 5000, 0.2)
	if c.Uprising.Held < 0.05 {
		t.Errorf("held %g at the start", c.Uprising.Held)
	}
	full := *c
	full.Uprising = nil
	if c.outputFactor() >= full.outputFactor() {
		t.Error("what the machines hold still works for us")
	}
	fight(t, w, c)
	if c.Uprising != nil || c.Machines || c.Owner != 0 || c.Population() < 5e8 {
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
		w.startUprising(c, TechStrongAI, ResearchLab, 5000, 0.5)
		return c.Uprising.Held
	}
	if before, after := held(false), held(true); math.Abs(after-before) > 1e-9*before {
		t.Errorf("machines hold %g without military technology, %g with all of it", before, after)
	}
}

func TestUprisingLowersDecadence(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, TechStrongAI, ResearchLab, 5000, 0.8)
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
	w.startUprising(c, TechStrongAI, ResearchLab, 5000, 1)
	c.Uprising.Machines = 1e8
	fight(t, w, c)
	if !c.Machines || c.Owner == 0 || c.Population() != 0 || c.facilities() == 0 {
		t.Fatalf("overwhelming uprising: machines %v, owner %d, %d people, %d facilities", c.Machines, c.Owner, c.Population(), c.facilities())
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
	if garrison(c) != machineGarrison*float64(c.facilities()) {
		t.Errorf("garrison %g with %d facilities", garrison(c), c.facilities())
	}

	// Troops take the world back.
	w.Ships = []Ship{{ID: 1, Body: c.Body, Troops: 1e6, HP: 1}}
	for range 60 {
		w.groundStep()
	}
	if c.Owner != 0 || c.Machines || w.Wars() != 0 {
		t.Errorf("not retaken: owner %d, machines %v, %d wars", c.Owner, c.Machines, w.Wars())
	}
}

func TestNothingLeft(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, TechStrongAI, ResearchLab, 5000, 1)
	c.Uprising.Facilities = 10 * c.facilities() // most are gone already
	c.Uprising.Machines = 1e8
	fight(t, w, c)
	if c.Owner != 0 || c.Machines || c.Population() != 0 || len(c.Facilities) != 0 {
		t.Errorf("owner %d, machines %v, %d people, %d facilities", c.Owner, c.Machines, c.Population(), c.facilities())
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
		w.startUprising(c, TechStrongAI, ResearchLab, 5000, 0.8)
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

	got, w, _ := run(func(w *World, c *Colony) { w.Ships = []Ship{{ID: 1, Body: c.Body, Troops: 1e5, HP: 1}} })
	if got >= base || w.Ships[0].Troops >= 1e5 {
		t.Errorf("troops: %g machines, %g without; %g troops left", got, base, w.Ships[0].Troops)
	}

	got, w, c := run(func(w *World, c *Colony) {
		w.learn(TechKineticBombardment)
		w.Ships = []Ship{{ID: 1, Body: c.Body, Bombard: true, HP: 1, Stats: ClassStats{Attack: 1000}}}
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

func TestShutdownClosesSource(t *testing.T) {
	w, c := uprisingWorld(1)
	if err := w.Apply(SetShutdown{Colony: c.ID, On: true}); err == nil {
		t.Error("shutdown without an uprising")
	}
	c.addFacilities(AutomatedLab, 0, 5)
	w.startUprising(c, TechStrongAI, ResearchLab, 5000, 0.1)
	c.Uprising.Shutdown = true
	for _, typ := range []FacilityType{ResearchLab, AutomatedLab} {
		if f := (Facility{Type: typ, Count: 1}); c.usefulStaff(&f) != 0 {
			t.Errorf("%v still open", typ)
		}
	}
	if f := (Facility{Type: School, Count: 1}); c.usefulStaff(&f) == 0 {
		t.Error("schools closed too")
	}
}

func TestSaveUprising(t *testing.T) {
	w, c := uprisingWorld(1)
	w.startUprising(c, TechStrongAI, ResearchLab, 5000, 0.5)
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
