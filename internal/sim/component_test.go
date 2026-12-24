package sim

import (
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestComponentTable(t *testing.T) {
	names := map[string]bool{}
	for i, c := range ShipComponents {
		if c.Name == "" || names[c.Name] || c.Mass <= 0 {
			t.Errorf("component %d: missing or duplicate name, or no mass", i)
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

// fitted returns a class of the given modules with the hulls it needs and,
// if it has any automation, enough of it.
func fitted(w *World, parts ...Part) ShipClass {
	c := ShipClass{Name: "Fitted", Parts: parts}
	w.FitStructure(&c, true, true)
	return c
}

// docRows returns the cells of the table rows in docs/design/ships.md between
// two headings, without header and separator rows.
func docRows(t *testing.T, from, to string) [][]string {
	t.Helper()
	data, err := os.ReadFile("../../docs/design/ships.md")
	if err != nil {
		t.Fatal(err)
	}
	_, text, ok := strings.Cut(string(data), "\n"+from+"\n")
	text, _, ok2 := strings.Cut(text, "\n"+to+"\n")
	if !ok || !ok2 {
		t.Fatalf("no section from %q to %q", from, to)
	}
	var rows [][]string
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if !strings.HasPrefix(l, "|") || strings.HasPrefix(l, "|-") || i+1 < len(lines) && strings.HasPrefix(lines[i+1], "|-") {
			continue
		}
		cells := strings.Split(strings.Trim(l, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		rows = append(rows, cells)
	}
	return rows
}

// number reads the number a table cell starts with; spaces group its digits.
func number(t *testing.T, cell string) float64 {
	t.Helper()
	digits := regexp.MustCompile(`^[0-9. ]*`).FindString(cell)
	if digits = strings.ReplaceAll(digits, " ", ""); digits == "" {
		return 0
	}
	n, err := strconv.ParseFloat(digits, 64)
	if err != nil {
		t.Fatalf("cell %q: %v", cell, err)
	}
	return n
}

// The module tables of ships.md and ShipComponents agree.
func TestModulesMatchDocs(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range docRows(t, "### Modules", "### Power") {
		i := slices.IndexFunc(ShipComponents[:], func(c Component) bool { return strings.EqualFold(c.Name, r[0]) })
		if i < 0 {
			t.Errorf("no module %q", r[0])
			continue
		}
		c := &ShipComponents[i]
		seen[c.Name] = true
		if c.Mass != number(t, r[2])*tonne || float64(c.Crew) != number(t, r[3]) || c.Power != number(t, r[4])*kilowatt || c.Points != number(t, r[5]) {
			t.Errorf("%s: %g kg, %d crew, %g W, %g points; ships.md says %v", c.Name, c.Mass, c.Crew, c.Power, c.Points, r[2:6])
		}
		from := strings.TrimSuffix(r[1], " (core)")
		switch {
		case from == "start":
			if c.Tech != NoTech && !slices.Contains([]TechID{TechAutonomousProbes, TechEntanglementRelay, TechKineticInterceptors, TechMilitaryDoctrine}, c.Tech) {
				t.Errorf("%s needs %s, ships.md has it from the start", c.Name, Techs[c.Tech].Name)
			}
		case c.Tech == NoTech || Techs[c.Tech].Name != from:
			t.Errorf("%s: technology %d, ships.md says %s", c.Name, c.Tech, from)
		}
		// What it does, where the number stands first.
		does, want := number(t, r[6]), 0.0
		switch {
		case c.Attack > 0:
			want = c.Attack
		case c.IsDrive():
			want = c.Thrust / 1000 // kN
			if want >= 1000 {
				want /= 1000 // MN
			}
			if !strings.Contains(strings.ReplaceAll(r[6], " ", ""), strconv.Itoa(int(c.ExhaustVelocity/1000))+"km/s") {
				t.Errorf("%s: exhaust %g m/s, ships.md says %s", c.Name, c.ExhaustVelocity, r[6])
			}
		case c.Berths > 0:
			want = float64(c.Berths)
		case c.Supplies > 0 && c.Troops+float64(c.Colonists+c.Passengers) == 0:
			want = c.Supplies
		case c.Propellant > 0:
			want = c.Propellant / tonne
		case c.WarpSpeed > 0:
			want = c.WarpSpeed
		case c.WarpFuel > 0:
			want = c.WarpFuel
		case c.Solar > 0:
			want = c.Solar / kilowatt
		case c.Reactor > 0:
			want = c.Reactor / kilowatt / 1000 // MW
		case c.Survey > 0:
			want = c.Survey
		case c.HP > 0 && c.Name != "hull":
			want = c.HP
		case c.Passengers > 0 && !c.Cryo:
			want = float64(c.Passengers)
		case c.Troops > 0 && !c.Cryo:
			want = c.Troops
		}
		if does != want {
			t.Errorf("%s: does %g, ships.md says %q", c.Name, want, r[6])
		}
	}
	if len(seen) != int(NumComponents) {
		t.Errorf("%d of %d modules are in ships.md", len(seen), NumComponents)
	}
	// Numbers inside sentences there.
	for _, tt := range []struct {
		name      string
		got, want float64
	}{
		{"hull hit points", ShipComponents[CompHull].HP, 50},
		{"hull payload", hullPayload, 125 * tonne},
		{"automation", ShipComponents[CompAutomation].Automates, 1000 * tonne},
		{"self-healing", ShipComponents[CompSelfHealingHull].Repair, 0.05},
		{"scoops", ShipComponents[CompScoops].Scoop, 50},
		{"colonists", float64(ShipComponents[CompColony].Colonists), 10000},
		{"cryo colonists", float64(ShipComponents[CompCryoColony].Colonists), 10000},
		{"cryo passengers", float64(ShipComponents[CompCryoPassenger].Passengers), 10000},
		{"cryo soldiers", ShipComponents[CompCryoTroopBay].Troops, 1000},
		{"colony supplies", ShipComponents[CompColony].Supplies * personSupplies, 3650},
		{"passenger supplies", ShipComponents[CompPassenger].Supplies * personSupplies, 3650},
		{"troop supplies", ShipComponents[CompTroopBay].Supplies * personSupplies, 180},
		{"Whipple shield", ShipComponents[CompWhipple].Intercept, 5},
		{"point defense", ShipComponents[CompPointDefense].Intercept, 8},
		{"magnetic shield", ShipComponents[CompMagneticShield].Intercept, 15},
		{"jamming", ShipComponents[CompECM].Jamming, 0.1},
		{"von Neumann", ShipComponents[CompVonNeumann].Replicate, 5},
	} {
		if !near(tt.got, tt.want) {
			t.Errorf("%s: %g, want %g", tt.name, tt.got, tt.want)
		}
	}
}

// Every starting class is valid once its technologies are known, and those
// in the table of ships.md have the numbers given there.
func TestStartingClassesMatchDocs(t *testing.T) {
	all := &World{}
	for i := range all.Research.Known {
		all.Research.Known[i] = true // without their modifiers
	}
	classes := StartingClasses()
	for i := range classes {
		if err := classes[i].validate(all); err != nil {
			t.Error(err)
		}
	}
	rows := docRows(t, "### Starting classes", "### Class designer")
	if len(rows) == 0 {
		t.Fatal("no table of starting classes")
	}
	for _, r := range rows {
		i := slices.IndexFunc(classes, func(c ShipClass) bool { return c.Name == r[0] })
		if i < 0 {
			t.Errorf("no class %q", r[0])
			continue
		}
		st := classes[i].Stats()
		for _, c := range []struct {
			what      string
			got, want float64
		}{
			{"t", st.DryMass / tonne, number(t, r[2])},
			{"points", st.Points, number(t, r[3])},
			{"km/s", st.DeltaV(st.Propellant, 0) / 1000, number(t, r[4])},
		} {
			if math.Abs(c.got-c.want) > 0.02*c.want {
				t.Errorf("%s: %g %s, ships.md says %g", r[0], c.got, c.what, c.want)
			}
		}
	}
}

func TestClassStats(t *testing.T) {
	c := ShipClass{Name: "test", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 2}, {CompTank, 1}, {CompQuarters, 1}, {CompSupplies, 1}}}
	s := c.Stats()
	wantDry := float64(20+2*10+20+15+4) * tonne
	if !near(s.DryMass, wantDry) || !near(s.Thrust, 6e5) || !near(s.Propellant, 500*tonne) || s.Crew != 4 || s.Berths != 20 || !near(s.Points, 6500) {
		t.Errorf("stats %+v", s)
	}
	// Rocket equation: dv = ve ln(m0/m1).
	full := s.DeltaV(s.Propellant, 0)
	want := 9000 * math.Log((wantDry+500*tonne)/wantDry)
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
	if !near(s.Acceleration(s.Propellant, 0), 6e5/(wantDry+500*tonne)) {
		t.Error("acceleration")
	}
}

func TestClassValidate(t *testing.T) {
	w := &World{}
	w.Research.Known[TechAutonomousProbes] = true
	good := []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 1}, {CompQuarters, 1}, {CompSupplies, 1}, {CompSolarReactor, 1}}
	// with returns the good class with n modules of type c.
	with := func(c ComponentType, n int) ShipClass {
		cl := ShipClass{Name: "test", Parts: slices.Clone(good)}
		cl.Set(c, n)
		return cl
	}
	for _, tt := range []struct {
		name  string
		class ShipClass
		want  string // part of the error, "" for a valid class
	}{
		{"good", with(CompHull, 1), ""},
		{"no name", ShipClass{Parts: good}, "name"},
		{"no hull", with(CompHull, 0), "1 hulls"},
		{"no drive", with(CompThermalRocket, 0), "drive"},
		{"no tank", with(CompTank, 0), "propellant tank"},
		{"no berths", with(CompQuarters, 0), "berths"},
		{"no supplies", with(CompSupplies, 0), "supplies"},
		{"locked", with(CompFusionDrive, 1), "technology"},
		{"no power", with(CompSolarReactor, 0), "power"},
		{"automated", ShipClass{Name: "probe", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 1}, {CompAutomation, 1}, {CompSolarReactor, 1}}}, ""},
		{"too little automation", ShipClass{Name: "probe", Parts: []Part{{CompHull, 50}, {CompThermalRocket, 1}, {CompTank, 1}, {CompAutomation, 1}, {CompSolarReactor, 1}}}, "2 automation modules"},
	} {
		err := tt.class.validate(w)
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%s: %v, want %q", tt.name, err, tt.want)
		}
	}
	two := with(CompFusionDrive, 1)
	w.learn(TechFusionDrive)
	if two.validate(w) == nil {
		t.Error("two kinds of sublight drives accepted")
	}
}

func TestClassAvailable(t *testing.T) {
	tests := []struct {
		name  string
		techs []TechID
		want  bool
	}{
		{name: "Ark colony ship", want: true},
		{name: "Wayfarer warp scout"},
		{name: "Wayfarer warp scout", techs: []TechID{TechFusionDrive, TechWarpDrive, TechEntanglementRelay, TechGasGiantHarvesting}, want: true},
		{name: "Wayfarer warp scout", techs: []TechID{TechFusionDrive}},
		{name: "Sentinel frigate", want: true},
		{name: "Lancer warp gunship", techs: []TechID{TechFusionDrive, TechWarpDrive, TechCoilguns}},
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
