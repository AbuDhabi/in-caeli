package sim

import "testing"

func TestGravityStrain(t *testing.T) {
	for _, tt := range []struct {
		name  string
		g     float64 // Earth gravities
		typ   ColonyType
		adapt bool
		want  float64
	}{
		{"1 g", 1, Settlement, false, 1},
		{"0.25 g", 0.25, Settlement, false, 1.3},
		{"2 g", 2, Settlement, false, 1.15},
		{"0.25 g adapted", 0.25, Settlement, true, 1.15},
		{"habitat", 0.25, Habitat, false, 1.65},
		{"habitat at 1 g", 1, Habitat, false, 1.65},
		{"habitat adapted", 0.25, Habitat, true, 1.325},
		{"below the band", 0.01, Settlement, false, 1},
	} {
		w, c := bareColony(1e6)
		w.Bodies[0].Mass, w.Bodies[0].Radius = tt.g*EarthMass, EarthRadius
		c.Type = tt.typ
		if tt.adapt {
			w.Research.Mods[ModGravityStrain] = -0.5
		}
		if got := w.GravityStrain(c); !near(got, tt.want) {
			t.Errorf("%s: strain %g, want %g", tt.name, got, tt.want)
		}
		if w.learn(TechSpinHabitats); tt.typ == Habitat && w.GravityStrain(c) != 1 {
			t.Errorf("%s: strain %g in spinning habitats, want 1", tt.name, w.GravityStrain(c))
		}
	}
}

func TestSettle(t *testing.T) {
	for _, tt := range []struct {
		hab        int
		from, want ColonyType
	}{
		{SettlementHabitability, Habitat, Settlement},
		{SettlementHabitability - 1, Settlement, Habitat},
		{SettlementHabitability, Settlement, Settlement},
	} {
		w, c := bareColony(1e6)
		w.Bodies[0].Habitability = tt.hab
		c.Type = tt.from
		w.settle(c)
		if c.Type != tt.want {
			t.Errorf("habitability %d, %v: became %v, want %v", tt.hab, tt.from, c.Type, tt.want)
		}
	}
}
