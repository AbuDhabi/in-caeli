package gen

import (
	"math"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestLifeGeneration(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	for ab := range sim.NumAbundances {
		cands, alive, complexN, anomalous, falsePos := 0, 0, 0, 0, 0
		for i := range 6000 {
			sys := generate(21, i, false, false, ab, 0, sim.Era{}, HomeEarthlike)
			s := &sys.star
			check := func(p *planet, a float64) {
				ok, top := candidate(p, s, a)
				if !ok && p.biosphere > 0 {
					t.Fatalf("life on a non-candidate %v", p.kind)
				}
				if p.biosphere > top || p.biosphere > sim.Complex {
					t.Fatalf("level %d above the cap %d", p.biosphere, top)
				}
				if (p.biosphere > 0) != (p.life != nil) || (p.life != nil && p.life.Description == "") {
					t.Fatalf("level %d with life %+v", p.biosphere, p.life)
				}
				if ok {
					cands++
				}
				if p.biosphere >= sim.Microbial {
					alive++
				}
				if p.biosphere == sim.Complex {
					complexN++
					if complexChance(s) == 0 {
						t.Fatalf("complex life around a %v star of %g Gyr", s.Class, s.Age)
					}
				}
				if p.anomaly != "" {
					anomalous++
					if p.biosphere < sim.Microbial {
						falsePos++
					}
				}
			}
			for j := range sys.planets {
				check(&sys.planets[j], sys.planets[j].a)
			}
			for j := range sys.moons {
				check(&sys.moons[j], sys.planets[sys.moons[j].parent].a)
			}
		}
		share := float64(alive) / float64(cands)
		sigma := math.Sqrt(ab.Chance() * (1 - ab.Chance()) / float64(cands))
		t.Logf("%v: %d candidates, %d alive (%.3f), %d complex, %d anomalies, %d false", ab, cands, alive, share, complexN, anomalous, falsePos)
		if math.Abs(share-ab.Chance()) > 4*sigma {
			t.Errorf("%v: life on %.3f of candidates, want %.3f", ab, share, ab.Chance())
		}
		if complexN == 0 || falsePos == 0 || falsePos == anomalous {
			t.Errorf("%v: %d complex, %d of %d anomalies false", ab, complexN, falsePos, anomalous)
		}
	}
}

func TestLifeDeterministic(t *testing.T) {
	a := NewWorld(8, DefaultOptions())
	b := NewWorld(8, DefaultOptions())
	if a.Bodies[a.Home].Life == nil || a.Bodies[a.Home].Biosphere != sim.Complex {
		t.Error("home world without its biosphere")
	}
	for i := range a.Bodies {
		if a.Bodies[i].Anomaly != b.Bodies[i].Anomaly || a.Bodies[i].Biosphere != b.Bodies[i].Biosphere {
			t.Fatal("life differs between runs")
		}
	}
}
