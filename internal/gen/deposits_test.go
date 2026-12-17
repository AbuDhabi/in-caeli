package gen

import (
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
