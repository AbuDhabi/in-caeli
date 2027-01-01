package sim

import "testing"

func TestAddClass(t *testing.T) {
	w := solarWorld()
	n := len(w.Classes)
	probe := ShipClass{Name: "Probe", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 1}, {CompQuarters, 1}, {CompSupplies, 1}, {CompSolarReactor, 1}}}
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
	bigger := append([]Part{{CompTank, 1}}, probe.Parts...)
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
	w.Colonies[0].Queue = nil
	w.Ships = append(w.Ships, Ship{ID: w.NextShip, Class: "probe"})
	if applyNow(w, AddClass{Class: probe}) == nil {
		t.Error("overwrote a built class")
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

// A retired class is deleted once it has no ships and no orders (human); the
// orders for other classes stay what they were.
func TestDropRetired(t *testing.T) {
	w := solarWorld()
	n := len(w.Classes)
	first, second, last := w.Classes[0], w.Classes[1], w.Classes[n-1].Name
	c := &w.Colonies[0]
	c.Queue = []BuildItem{{Ship: true, Class: 1}, {Ship: true, Class: n - 1}, {Type: Refinery}}
	w.launch(c, &second, second.Stats())
	w.Ships[0].Silent = &Silence[Ship]{Known: Ship{Queue: []BuildItem{{Ship: true, Class: n - 1}}}}

	// Without ships at once.
	if err := applyNow(w, RetireClass{Class: 0, Retired: true}); err != nil || len(w.Classes) != n-1 || w.ClassIndex(first.Name) >= 0 {
		t.Fatalf("%d classes of %d: %v", len(w.Classes), n, err)
	}
	named := func(it BuildItem) string { return w.Classes[it.Class].Name }
	if named(c.Queue[0]) != second.Name || named(c.Queue[1]) != last || named(w.Ships[0].Silent.Known.Queue[0]) != last || c.Queue[2] != (BuildItem{Type: Refinery}) {
		t.Errorf("orders are now %v", c.Queue)
	}
	if !w.hasParts(first.Parts) {
		t.Error("would suggest the deleted design again")
	}

	// With an order or a ship it stays until they are gone.
	if applyNow(w, RetireClass{Class: 0, Retired: true}); w.ClassIndex(second.Name) != 0 || !w.Classes[0].Retired {
		t.Fatal("deleted a class with a ship and an order")
	}
	day := func() {
		for range 24 {
			w.Tick()
		}
	}
	c.Queue = nil
	if day(); w.ClassIndex(second.Name) != 0 {
		t.Error("deleted a class with a ship")
	}
	w.Ships = nil
	if day(); w.ClassIndex(second.Name) >= 0 || len(w.Classes) != n-2 {
		t.Errorf("%d classes left after the last ship, want %d", len(w.Classes), n-2)
	}
}

// Optimize gives the fewest modules that do: one less and something is missing.
func TestOptimize(t *testing.T) {
	w := solarWorld()
	for i := range w.Research.Known {
		w.Research.Known[i] = true
	}
	base := ShipClass{Name: "Probe", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 2}, {CompTank, 3}, {CompConstruction, 1}, {CompLaser, 2}}}
	all := []ComponentType{CompHull, CompQuarters, CompSupplies, CompReactor}
	optimal := func(c ShipClass, ts ...ComponentType) ShipClass {
		c.Parts = append([]Part(nil), c.Parts...)
		for range 3 { // each can need more of the others
			for _, m := range ts {
				w.Optimize(&c, m, true, true)
			}
		}
		return c
	}
	c := optimal(base, all...)
	if err := w.ValidateClass(&c); err != nil {
		t.Fatal(err)
	}
	if st := c.Stats(); c.Count(CompSupplies)*3000 < st.Crew*crewDays || (c.Count(CompSupplies)-1)*3000 >= st.Crew*crewDays {
		t.Errorf("%d supply stores for %d crew", c.Count(CompSupplies), st.Crew)
	}
	for _, m := range []ComponentType{CompHull, CompQuarters, CompReactor} {
		less := ShipClass{Name: c.Name, Parts: append([]Part(nil), c.Parts...)}
		if less.Set(m, c.Count(m)-1); w.ValidateClass(&less) == nil {
			t.Errorf("%d %s are more than needed", c.Count(m), ShipComponents[m].Name)
		}
	}

	// Too many come down as well, and what is no one's need is left alone.
	many := c
	many.Parts = append([]Part(nil), c.Parts...)
	for _, m := range all {
		many.Set(m, 500)
	}
	if many = optimal(many, all...); !samePart(many.Parts, c.Parts) {
		t.Errorf("from too many: %v, want %v", many.Parts, c.Parts)
	}
	if w.Optimize(&many, CompTank, true, true); !samePart(many.Parts, c.Parts) {
		t.Error("changed the tanks")
	}

	// Recycling takes the place of the stores, and solar reactors that of nuclear ones.
	green := c
	green.Parts = append([]Part(nil), c.Parts...)
	green.Set(CompSupplies, 0)
	green.Set(CompReactor, 0)
	green = optimal(green, CompHull, CompQuarters, CompRecycling, CompSolarReactor)
	if err := w.ValidateClass(&green); err != nil {
		t.Error(err)
	}
	if w.Optimize(&green, CompSupplies, true, true); green.Count(CompSupplies) != 0 {
		t.Errorf("%d supply stores for a crew that recycling feeds", green.Count(CompSupplies))
	}
	if w.Optimize(&green, CompReactor, true, true); green.Count(CompReactor) != 0 {
		t.Errorf("%d nuclear reactors beside enough solar ones", green.Count(CompReactor))
	}

	// An automated ship needs nothing for a crew.
	auto := optimal(c, CompAutomation, CompQuarters, CompSupplies, CompRecycling, CompReactor)
	if st := auto.Stats(); !st.Automated || st.Berths != 0 || st.Supplies != 0 || st.Recycles != 0 || w.ValidateClass(&auto) != nil {
		t.Errorf("automated: %+v, %v", auto.Parts, w.ValidateClass(&auto))
	}
}
