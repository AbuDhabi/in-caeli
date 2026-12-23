package sim

import (
	"math"
	"slices"
	"testing"
)

func TestComponentTable(t *testing.T) {
	names := map[string]bool{}
	for i, c := range ShipComponents {
		if c.Name == "" || names[c.Name] || c.Mass <= 0 || len(c.Cost) == 0 {
			t.Errorf("component %d: missing or duplicate name, mass or cost", i)
		}
		names[c.Name] = true
		if c.Tech == NoTech {
			continue
		}
		if c.Tech < 0 || c.Tech >= NumTechs {
			t.Errorf("%s: bad tech %d", c.Name, c.Tech)
			continue
		}
		var unlocks []string
		for _, e := range Techs[c.Tech].Effects {
			if e.Kind == UnlockComponent {
				unlocks = append(unlocks, e.Name)
			}
		}
		if !slices.Contains(unlocks, c.Name) {
			t.Errorf("%s: technology %s does not unlock it (unlocks %v)", c.Name, Techs[c.Tech].Name, unlocks)
		}
	}
}

func TestClassStats(t *testing.T) {
	c := ShipClass{Name: "test", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 2}, {CompTank, 5}, {CompQuarters, 1}, {CompSupplies, 1}, {CompCargo, 1}}}
	s := c.Stats()
	wantDry := (20 + 2*10 + 5*2 + 10 + 2 + 5) * tonne
	if !near(s.DryMass, float64(wantDry)) || !near(s.Thrust, 6e5) || !near(s.Propellant, 200*tonne) || s.Crew != 4 || s.Berths != 10 {
		t.Errorf("stats %+v", s)
	}
	if !near(s.Work, float64(wantDry)/tonne*ShipDaysPerTonne) || !near(s.Cost[Alloys], 20+20+20+10+2+5) {
		t.Errorf("work %g, alloys %g", s.Work, s.Cost[Alloys])
	}
	// Rocket equation: dv = ve ln(m0/m1).
	full := s.DeltaV(s.Propellant, 0)
	want := 9000 * math.Log(float64(wantDry+200*tonne)/float64(wantDry))
	if !near(full, want) {
		t.Errorf("delta-v %g, want %g", full, want)
	}
	if got := s.DeltaV(s.Propellant, 100*tonne); got >= full {
		t.Errorf("cargo does not lower delta-v: %g", got)
	}
	// Burning the propellant for half the delta-v leaves the other half.
	burn := s.PropellantFor(full/2, s.Propellant, 0)
	if rest := s.DeltaV(s.Propellant-burn, 0); !near(rest, full/2) {
		t.Errorf("after half the delta-v, %g left, want %g", rest, full/2)
	}
	if !near(s.Acceleration(s.Propellant, 0), 6e5/float64(wantDry+200*tonne)) {
		t.Error("acceleration")
	}
}

func TestClassValidate(t *testing.T) {
	w, all := &World{}, &World{}
	for i := range all.Research.Known {
		all.Research.Known[i] = true
	}
	for _, c := range StartingClasses() {
		s := c.Stats()
		if s.WarpSpeed > 0 || s.Attack > 0 || s.Skim > 0 || s.Refine > 0 {
			// FTL classes, warships and giant harvesters wait for their technologies.
			if c.validate(w) == nil || c.validate(all) != nil {
				t.Errorf("%s: %v with no technology, %v with all", c.Name, c.validate(w), c.validate(all))
			}
		} else if err := c.validate(w); err != nil {
			t.Errorf("starting class: %v", err)
		}
		if s.WarpSpeed > 0 || s.Skim > 0 || s.Refine > 0 {
			continue // fusion drives
		}
		if dv := s.DeltaV(s.Propellant, 0); dv < 12000 || dv > 25000 {
			t.Errorf("%s: delta-v %.0f m/s, want 12 to 25 km/s", c.Name, dv)
		}
	}
	bad := []ShipClass{
		{Name: "no hull", Parts: []Part{{CompThermalRocket, 1}, {CompTank, 1}, {CompQuarters, 1}, {CompSupplies, 1}}},
		{Name: "no drive", Parts: []Part{{CompHull, 1}, {CompTank, 1}, {CompQuarters, 1}, {CompSupplies, 1}}},
		{Name: "no berths", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 1}, {CompSupplies, 1}}},
		{Name: "locked", Parts: []Part{{CompHull, 1}, {CompFusionDrive, 1}, {CompTank, 1}, {CompQuarters, 1}, {CompSupplies, 1}, {CompSolarArray, 1}}},
		{Name: "no power", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 1}, {CompQuarters, 1}, {CompSupplies, 1}}},
		{Name: "", Parts: []Part{{CompHull, 1}}},
	}
	for _, c := range bad {
		if c.validate(w) == nil {
			t.Errorf("%q accepted", c.Name)
		}
	}
	w.learn(TechFusionDrive)
	if err := bad[3].validate(w); err != nil {
		t.Errorf("fusion drive after the technology: %v", err)
	}
}

func TestClassAvailable(t *testing.T) {
	tests := []struct {
		name  string
		techs []TechID
		want  bool
	}{
		{name: "Mule freighter", want: true},
		{name: "Wayfarer scout"},
		{name: "Wayfarer scout", techs: []TechID{TechFusionDrive, TechWarpDrive, TechEntanglementRelay}, want: true},
		{name: "Wayfarer scout", techs: []TechID{TechFusionDrive}},
		{name: "Sentinel frigate", want: true},
		{name: "Lancer warp gunship", techs: []TechID{TechFusionReactor, TechFusionDrive, TechWarpDrive, TechCoilguns}},
	}

	for _, tc := range tests {
		w := testWorld()
		for _, tech := range tc.techs {
			w.Research.Known[tech] = true
		}

		var class *ShipClass
		for i := range w.Classes {
			if w.Classes[i].Name == tc.name {
				class = &w.Classes[i]
				break
			}
		}
		if class == nil {
			t.Fatalf("class %q not found", tc.name)
		}

		if got := w.ClassAvailable(class); got != tc.want {
			t.Errorf("ClassAvailable(%q) with techs %v = %v, want %v", tc.name, tc.techs, got, tc.want)
		}
	}
}
