package sim

import "testing"

func TestAddClass(t *testing.T) {
	w := solarWorld()
	n := len(w.Classes)
	probe := ShipClass{Name: "Probe", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 5}, {CompQuarters, 1}, {CompSupplies, 1}, {CompSolarArray, 1}}}
	if err := applyNow(w, AddClass{Class: probe}); err != nil || len(w.Classes) != n+1 {
		t.Fatalf("add: %v", err)
	}
	for _, bad := range []ShipClass{
		{Name: "No drive", Parts: []Part{{CompHull, 1}, {CompTank, 1}}},
		{Name: "Laser boat", Parts: append([]Part{{CompLaser, 1}}, probe.Parts...)}, // no technology
		{Name: "", Parts: probe.Parts},
	} {
		if applyNow(w, AddClass{Class: bad}) == nil {
			t.Errorf("accepted %q", bad.Name)
		}
	}
	// An unused class is overwritten in place, matching the name in any case.
	bigger := append([]Part{{CompTank, 5}}, probe.Parts...)
	if err := applyNow(w, AddClass{Class: ShipClass{Name: "probe", Parts: bigger}}); err != nil || len(w.Classes) != n+1 || w.Classes[n].Name != "probe" {
		t.Fatalf("overwrite unused: %v, %d classes", err, len(w.Classes))
	}
	// Queued or built, it is not.
	if err := applyNow(w, AddShipOrder{Colony: 0, Class: n}); err != nil {
		t.Fatal(err)
	}
	if applyNow(w, AddClass{Class: probe}) == nil {
		t.Error("overwrote a queued class")
	}
	w.Colonies[0].ShipQueue = nil
	w.Ships = append(w.Ships, Ship{ID: w.NextShip, Class: "probe"})
	if applyNow(w, AddClass{Class: probe}) == nil {
		t.Error("overwrote a built class")
	}
	w.Ships = w.Ships[:len(w.Ships)-1]
	if err := applyNow(w, RetireClass{Class: n, Retired: true}); err != nil || applyNow(w, AddShipOrder{Colony: 0, Class: n}) == nil {
		t.Error("ordered a retired class")
	}
}

func TestSuggestedClasses(t *testing.T) {
	w := solarWorld()
	if s := w.SuggestedClasses(); len(s) != 0 {
		t.Errorf("suggestions with nothing to upgrade: %v", s)
	}
	w.Research.Known[TechFusionReactor] = true
	w.Research.Known[TechFusionDrive] = true
	s := w.SuggestedClasses()
	var ark2 *ShipClass
	for i := range s {
		if s[i].Name == "Ark colony ship Mk 2" {
			ark2 = &s[i]
		}
	}
	if ark2 == nil {
		t.Fatalf("no Ark upgrade in %v", s)
	}
	st := ark2.Stats()
	if st.ExhaustVelocity != ShipComponents[CompFusionDrive].ExhaustVelocity || st.Berths < st.Crew {
		t.Errorf("Ark Mk 2: exhaust %g, berths %d for %d crew", st.ExhaustVelocity, st.Berths, st.Crew)
	}
	// Once added, it is not suggested again; Automatic adds the rest.
	applyNow(w, AddClass{Class: *ark2})
	for _, c := range w.SuggestedClasses() {
		if c.Name == "Ark colony ship Mk 2" || c.Name == "Ark colony ship Mk 2 Mk 2" {
			t.Errorf("suggested again: %s", c.Name)
		}
	}
	n := len(w.Classes)
	w.DesignAuto = Automatic
	w.designAutomation()
	if len(w.Classes) <= n || len(w.SuggestedClasses()) != 0 {
		t.Errorf("automatic design: %d classes (was %d), %d still suggested", len(w.Classes), n, len(w.SuggestedClasses()))
	}
}
