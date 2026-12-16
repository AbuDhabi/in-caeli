package sim

import "testing"

func TestAddClass(t *testing.T) {
	w := solarWorld()
	n := len(w.Classes)
	probe := ShipClass{Name: "Probe", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 5}, {CompQuarters, 1}, {CompSupplies, 1}}}
	if err := applyNow(w, AddClass{Class: probe}); err != nil || len(w.Classes) != n+1 {
		t.Fatalf("add: %v", err)
	}
	for _, bad := range []ShipClass{
		{Name: "probe", Parts: probe.Parts}, // name taken, any case
		{Name: "No drive", Parts: []Part{{CompHull, 1}, {CompTank, 1}}},
		{Name: "Laser boat", Parts: append([]Part{{CompLaser, 1}}, probe.Parts...)}, // no technology
		{Name: "", Parts: probe.Parts},
	} {
		if applyNow(w, AddClass{Class: bad}) == nil {
			t.Errorf("accepted %q", bad.Name)
		}
	}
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
	var mule *ShipClass
	for i := range s {
		if s[i].Name == "Mule freighter Mk 2" {
			mule = &s[i]
		}
	}
	if mule == nil {
		t.Fatalf("no Mule upgrade in %v", s)
	}
	st := mule.Stats()
	if st.ExhaustVelocity != ShipComponents[CompFusionDrive].ExhaustVelocity || st.Berths < st.Crew {
		t.Errorf("Mule Mk 2: exhaust %g, berths %d for %d crew", st.ExhaustVelocity, st.Berths, st.Crew)
	}
	// Once added, it is not suggested again; Automatic adds the rest.
	applyNow(w, AddClass{Class: *mule})
	for _, c := range w.SuggestedClasses() {
		if c.Name == "Mule freighter Mk 2" || c.Name == "Mule freighter Mk 2 Mk 2" {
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
