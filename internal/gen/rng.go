// Package gen is procedural generation. Pure Go; it must not import Ebitengine.
// Formulas work in solar units (M☉, L☉, R☉, AU, M⊕, Gyr) as in
// docs/design/galaxy.md, and convert to SI when they build sim values.
package gen

import (
	"math"
	"math/rand/v2"
)

// Pipeline step constants. Each step has its own RNG stream per system.
const (
	stepStar = iota
	stepCompanion
	stepPlanets
	stepDetails
	stepMoons
	stepLife
	stepResources
	stepFinish // names and orbit angles
)

func newRand(seed uint64, index, step int) *rand.Rand {
	return rand.New(rand.NewPCG(seed, uint64(index)<<8|uint64(step)))
}

func uniform(r *rand.Rand, lo, hi float64) float64 { return lo + (hi-lo)*r.Float64() }

func logUniform(r *rand.Rand, lo, hi float64) float64 {
	return math.Exp(uniform(r, math.Log(lo), math.Log(hi)))
}

// poisson draws from a Poisson distribution (Knuth's method, fine for small means).
func poisson(r *rand.Rand, mean float64) int {
	limit, p, k := math.Exp(-mean), 1.0, 0
	for {
		p *= r.Float64()
		if p <= limit {
			return k
		}
		k++
	}
}

func rayleigh(r *rand.Rand, sigma float64) float64 {
	return sigma * math.Sqrt(-2*math.Log(1-r.Float64()))
}

// pick returns an index drawn with the given weights.
func pick(r *rand.Rand, weights []float64) int {
	sum := 0.0
	for _, w := range weights {
		sum += w
	}
	x := r.Float64() * sum
	for i, w := range weights {
		if x < w {
			return i
		}
		x -= w
	}
	return len(weights) - 1
}
