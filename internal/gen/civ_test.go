package gen

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestCivilizationPlacement(t *testing.T) {
	for seed := range uint64(10) {
		opt := DefaultOptions()
		opt.Civilizations, opt.MaxLevel = 8, 7
		if seed%2 == 1 {
			opt.MaxLevel = 5
		}
		w := NewWorld(seed, opt)
		home := w.HomeSystem()
		claimed := map[sim.SystemID]bool{}
		for _, p := range w.Polities {
			h := &w.Systems[p.HomeSystem]
			age := GenerateStar(seed, int(p.HomeSystem), sim.Era{}).Age
			if !qualifiesAsHost(&h.Star, age) || h.Companion != nil || w.SystemDistance(p.HomeSystem, home) < minCivDistance {
				t.Errorf("seed %d: %s hosted by an unsuitable system", seed, p.Name)
			}
			if p.Level < 4 || p.Level > opt.MaxLevel {
				t.Errorf("seed %d: level %d with cap %d", seed, p.Level, opt.MaxLevel)
			}
			if n := len(p.Systems) - 1; (p.Level == 7) != (n >= 1) || n > maxClaims {
				t.Errorf("seed %d: level %d holds %d extra systems", seed, p.Level, n)
			}
			for _, s := range p.Systems {
				if claimed[s] || s == home {
					t.Errorf("seed %d: system %d claimed twice or the home system", seed, s)
				}
				claimed[s] = true
			}
			if p.Level == 7 && (p.TechLead < -10 || p.TechLead > 290) {
				t.Errorf("seed %d: lead %g years", seed, p.TechLead)
			}
			if err := w.EnsureSystem(p.HomeSystem); err != nil {
				t.Fatal(err)
			}
			got := w.Polities[p.ID-1].Home
			if got == sim.NoBody || w.Bodies[got].Biosphere != p.Level || !strings.Contains(w.Bodies[got].Life.Description, p.Species.Name) {
				t.Errorf("seed %d: %s home world not forced", seed, p.Name)
			}
		}
		if len(w.Polities) == 0 {
			t.Errorf("seed %d: no civilizations", seed)
		}
	}
}

func TestSpeciesTraits(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	sum := map[string][sim.NumPsych]int{}
	n := map[string]int{}
	for range 3000 {
		sp := species(r)
		for i, v := range sp.Psych {
			if v < -2 || v > 2 {
				t.Fatalf("trait %d = %d", i, v)
			}
		}
		s := sum[sp.Ecology]
		for i, v := range sp.Psych {
			s[i] += v
		}
		sum[sp.Ecology] = s
		n[sp.Ecology]++
	}
	mean := func(e string, i int) float64 { return float64(sum[e][i]) / float64(n[e]) }
	if mean("colonial filter feeders", sim.Sociality) <= mean("solitary ambush predators", sim.Sociality)+1 {
		t.Error("colonial species are not more social than solitary ones")
	}
	if mean("pack hunters", sim.Hierarchy) <= mean("foraging omnivores", sim.Hierarchy) {
		t.Error("pack hunters are not more hierarchical")
	}
}
