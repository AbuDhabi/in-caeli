package gen

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func has(ds []sim.Deposit, r sim.Resource) bool {
	for _, d := range ds {
		if d.Resource == r && d.Amount > 0 {
			return true
		}
	}
	return false
}

func TestDeposits(t *testing.T) {
	icy, belts := 0, 0
	for i := range 300 {
		sys := generate(9, i, false, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		bs := sys.bodies(9, i)
		addDeposits(9, i, bs, sim.NoBody)
		for _, b := range bs {
			switch b.Kind {
			case sim.KindIcyWorld:
				icy++
				if !has(b.Deposits, sim.Volatiles) {
					t.Errorf("icy %s has no volatiles", b.Name)
				}
			case sim.KindAsteroidBelt:
				belts++
				if !has(b.Deposits, sim.Metals) {
					t.Errorf("%s has no metals", b.Name)
				}
			}
			for _, d := range b.Deposits {
				if d.Amount <= 0 || d.Access < 1 {
					t.Errorf("%s: deposit %+v", b.Name, d)
				}
			}
		}
	}
	if icy < 50 || belts < 10 {
		t.Errorf("sample too small: %d icy bodies, %d asteroid belts", icy, belts)
	}
}

func TestDepositsDeterministic(t *testing.T) {
	a, b := NewWorld(11, DefaultOptions()), NewWorld(11, DefaultOptions())
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed gives different worlds")
	}
	h := a.Bodies[a.Home]
	for _, r := range []sim.Resource{sim.Metals, sim.Silicates, sim.Volatiles, sim.RareElements, sim.Fissiles} {
		if !has(h.Deposits, r) {
			t.Errorf("home world lacks %v", r)
		}
	}
}

func TestDepositGeology(t *testing.T) {
	tests := []struct {
		name            string
		body            sim.Body
		mass            float64
		want            []sim.Resource
		notWant         []sim.Resource
		metalsAccessMin float64
		metalsAccessMax float64
	}{
		{
			name:            "wet rocky",
			body:            sim.Body{Kind: sim.KindRocky, Atmosphere: sim.AtmEarthlike, Hydrosphere: sim.HydroOceans},
			mass:            1,
			want:            []sim.Resource{sim.Metals, sim.Silicates, sim.Volatiles, sim.RareElements, sim.Fissiles},
			notWant:         []sim.Resource{sim.Helium3},
			metalsAccessMin: 1,
			metalsAccessMax: 3,
		},
		{
			name:            "big dry rocky",
			body:            sim.Body{Kind: sim.KindRocky, Atmosphere: sim.AtmEarthlike, Hydrosphere: sim.HydroNone},
			mass:            0.8,
			want:            []sim.Resource{sim.Metals, sim.Silicates, sim.Volatiles, sim.RareElements, sim.Fissiles},
			notWant:         []sim.Resource{sim.Helium3},
			metalsAccessMin: 1,
			metalsAccessMax: 3,
		},
		{
			name:            "dead airless dwarf",
			body:            sim.Body{Kind: sim.KindDwarfPlanet, Atmosphere: sim.AtmNone, Hydrosphere: sim.HydroNone},
			mass:            0.01,
			want:            []sim.Resource{sim.Metals, sim.Silicates, sim.Volatiles, sim.RareElements, sim.Fissiles, sim.Helium3},
			notWant:         nil,
			metalsAccessMin: 2,
			metalsAccessMax: 4,
		},
		{
			name:            "icy world",
			body:            sim.Body{Kind: sim.KindIcyWorld, Atmosphere: sim.AtmNone, Hydrosphere: sim.HydroNone},
			mass:            0.1,
			want:            []sim.Resource{sim.Volatiles, sim.Silicates, sim.Metals},
			notWant:         []sim.Resource{sim.RareElements, sim.Fissiles},
			metalsAccessMin: 5,
			metalsAccessMax: 8,
		},
	}
	for _, tc := range tests {
		for i := 0; i < 50; i++ {
			r := rand.New(rand.NewPCG(1, uint64(i)))
			b := tc.body
			ds := deposits(r, &b, tc.mass)
			for _, res := range tc.want {
				if !has(ds, res) {
					t.Errorf("%s seed %d: deposits missing %v, want present", tc.name, i, res)
				}
			}
			for _, res := range tc.notWant {
				if has(ds, res) {
					t.Errorf("%s seed %d: deposits contain %v, want absent", tc.name, i, res)
				}
			}
			for _, d := range ds {
				if d.Amount <= 0 {
					t.Errorf("%s seed %d: %v deposit Amount = %v, want > 0", tc.name, i, d.Resource, d.Amount)
				}
				if d.Resource == sim.Metals {
					if d.Access < tc.metalsAccessMin || d.Access > tc.metalsAccessMax {
						t.Errorf("%s seed %d: metals Access = %v, want in [%v, %v]", tc.name, i, d.Access, tc.metalsAccessMin, tc.metalsAccessMax)
					}
				}
			}
		}
	}
}
