package sim

import "testing"

// habitatInTow has a tug at Earth with a habitat of 50,000 people in tow.
func habitatInTow(t *testing.T) (w *World, tug ShipID, h *Colony) {
	t.Helper()
	w = solarWorld()
	w.learn(TechAutonomousProbes)
	cl := ShipClass{Name: "Tug", Parts: []Part{{CompHull, 30}, {CompThermalRocket, 20}, {CompTank, 100}, {CompAutomation, 10}, {CompTug, 1}}}
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	tug = w.Ships[0].ID
	w.addHabitat(RotatingHabitat, w.Home, "test")
	h = &w.Colonies[1]
	h.addPeople(50000)
	w.startJobs(h)
	h.Facilities[Refinery], h.Facilities[Shipyard] = true, true
	if err := applyNow(w, TowHabitat{Tug: tug, Colony: h.ID}); err != nil {
		t.Fatal(err)
	}
	return w, tug, h
}

func TestTowHabitat(t *testing.T) {
	w, tug, h := habitatInTow(t)
	s := w.Ship(tug)
	if w.carried(s) != Habitats[RotatingHabitat].Mass || w.CanTowHabitat(s, h) == nil {
		t.Errorf("tug carries %g kg", w.carried(s))
	}
	jobs := h.Share
	if jobs[JobIndustry] == 0 || w.Adrift(h) {
		t.Fatalf("coupled habitat at its world: %+v", jobs)
	}
	if err := applyNow(w, MoveShip{Ship: tug, Target: 2}); err != nil {
		t.Fatal(err)
	}
	if !w.UnderWay(h) || !w.Adrift(h) || w.IndustryPoints(h) != 0 || w.ResearchPoints(h) != 0 || w.Met(h, JobLifeSupport) < 1 {
		t.Errorf("under way %v: industry %g, research %g, life support %g", w.UnderWay(h), w.IndustryPoints(h), w.ResearchPoints(h), w.Met(h, JobLifeSupport))
	}
	if applyNow(w, SetJobTarget{Colony: h.ID, Job: JobIndustry, Share: 0.5}) == nil || applyNow(w, ReleaseTow{Tug: tug}) == nil {
		t.Error("job target or release accepted under way")
	}
	star := h.Body
	w.launch(&w.Colonies[0], &w.Classes[ark], w.Classes[ark].Stats())
	s = w.Ship(tug)
	other := &w.Ships[1]
	other.Body = star
	if applyNow(w, Settle{Ship: other.ID, Colony: h.ID}) == nil || w.ownAt(star, nil) != nil {
		t.Error("a ship reached a habitat under way")
	}
	days := int((s.Trip.Arrive-w.Time)/Day) + 1
	if days < 100 {
		t.Errorf("%g t moved to Mars in %d days", Habitats[h.Type].Mass/tonne, days)
	}
	people := h.Population()
	runDays(w, min(days-2, 400)) // life support holds
	h = &w.Colonies[1]
	if h.Failing || h.Population() < people*98/100 {
		t.Errorf("%d of %d people left under way, stability %g", h.Population(), people, h.Stability)
	}
	runDays(w, max(0, days-398))
	h = &w.Colonies[1]
	if h.Body != 2 || w.HabitatTug(h) != nil || h.Share[JobIndustry] == 0 {
		t.Errorf("after the trip at body %d, jobs %v, were %v", h.Body, h.Share, jobs)
	}
	w.addHabitat(RotatingHabitat, 2, "test")
	w.addHabitat(RotatingHabitat, w.Home, "test")
	earth, mars := w.Bodies[w.Home].Name, w.Bodies[2].Name
	for i, want := range []string{mars + " habitat 1", mars + " habitat 2", earth + " habitat 1"} {
		if got := w.Colonies[i+1].Name; got != want {
			t.Errorf("habitat called %s, want %s", got, want)
		}
	}
}

// A tug that is lost leaves its habitat in open space, from where another
// can fetch it. Habitats do not go through warp.
func TestLostHabitatTug(t *testing.T) {
	w, tug, h := habitatInTow(t)
	if err := applyNow(w, MoveShip{Ship: tug, Target: 2}); err != nil {
		t.Fatal(err)
	}
	spare := *w.Ship(tug)
	if err := applyNow(w, ScuttleShip{Ship: tug}); err != nil {
		t.Fatal(err)
	}
	if w.UnderWay(h) || !w.Adrift(h) {
		t.Fatal("still under way")
	}
	spare.ID, spare.Trip, spare.Body = tug+100, nil, h.Body
	w.Ships = append(w.Ships, spare)
	if err := applyNow(w, TowHabitat{Tug: spare.ID, Colony: h.ID}); err != nil {
		t.Error(err)
	}
	if err := applyNow(w, ReleaseTow{Tug: spare.ID}); err != nil || h.TowedBy != 0 {
		t.Errorf("release: %v", err)
	}
	if applyNow(w, TowHabitat{Tug: spare.ID, Colony: 0}) == nil {
		t.Error("towed the home world")
	}
}
