package sim

import (
	"math"
	"math/rand/v2"
)

// Research rates and thresholds. See docs/design/technology.md.
const (
	LabPoints         = 10.0   // research points per lab per day at full staff and power
	SchoolPoints      = 1.0    // research points per school per day
	BaseThreshold     = 200000 // points for a field's first breakthrough
	thresholdGrowth   = 1.15   // each breakthrough raises the field's threshold by this factor
	MaxFocus          = 10     // focus weights run from 0 to MaxFocus
	automationBoost   = 2      // focus added to a field that fixes a shortage
	kindSubAreaFactor = 2      // tech luck kind: weight factor for the least known sub-area
)

// TechLuck is the difficulty.tech_luck setting.
type TechLuck uint8

const (
	LuckNormal TechLuck = iota // long-eligible technologies gain weight
	LuckHarsh                  // pure weighted draw
	LuckKind                   // normal, plus a bonus for the least known sub-areas
)

// Research is the player's research state.
type Research struct {
	Focus         [NumFields]float64 // 0 to MaxFocus; all zero splits evenly
	Points        [NumFields]float64 // accumulated toward the next breakthrough
	Breakthroughs [NumFields]int
	Known         [NumTechs]bool
	Eligible      [NumTechs]bool // prerequisites known, not known itself
	EligibleSince [NumTechs]Time
	Luck          TechLuck
	Auto          ResearchAutomation
	Mods          [NumModifiers]float64 // sum of Modify effects of known technologies
	Daily         float64               // research points of the last day
}

// ResearchAutomation sets research focus by policy.
type ResearchAutomation struct {
	Mode     AutoMode
	Policy   [NumFields]float64 // preferred focus, 0 to MaxFocus
	Proposal [NumFields]float64 // Advised mode: the focus the game proposes
}

// Threshold returns the points needed for the next breakthrough in f.
func (r *Research) Threshold(f Field) float64 {
	return BaseThreshold * math.Pow(thresholdGrowth, float64(r.Breakthroughs[f]))
}

// Modifier returns the multiplier for m from known technologies, 1 + bonuses.
func (w *World) Modifier(m Modifier) float64 { return 1 + w.Research.Mods[m] }

// FacilityAvailable reports whether facility type t can be built: no
// technology unlocks it, or one that does is known.
func (w *World) FacilityAvailable(t FacilityType) bool {
	locked := false
	for _, tech := range Techs {
		for _, e := range tech.Effects {
			if e.Kind == UnlockFacility && e.Facility == t {
				if w.Research.Known[tech.ID] {
					return true
				}
				locked = true
			}
		}
	}
	return !locked
}

// Unlocked returns the names unlocked by known technologies with effects of
// kind k (components, policies or actions), in technology order.
func (w *World) Unlocked(k EffectKind) []string {
	var names []string
	for _, tech := range Techs {
		if !w.Research.Known[tech.ID] {
			continue
		}
		for _, e := range tech.Effects {
			if e.Kind == k {
				names = append(names, e.Name)
			}
		}
	}
	return names
}

// KnownInSubArea returns how many known technologies each sub-area of f has.
func (w *World) KnownInSubArea(f Field) []int {
	counts := make([]int, len(SubAreas[f]))
	for _, tech := range Techs {
		if tech.Field != f || !w.Research.Known[tech.ID] {
			continue
		}
		for i, s := range SubAreas[f] {
			if s == tech.SubArea {
				counts[i]++
			}
		}
	}
	return counts
}

// rand returns the world's random source, created from the seed on first use.
// TODO(M4): save the PCG state with MarshalBinary.
func (w *World) rand() *rand.Rand {
	if w.rng == nil {
		w.rngSrc = rand.NewPCG(w.Seed, 0x5eed)
		w.rng = rand.New(w.rngSrc)
	}
	return w.rng
}

// researchStep runs the daily research step: points from colonies split by
// focus, then breakthroughs.
func (w *World) researchStep() {
	r := &w.Research
	w.updateEligible()
	total := 0.0
	for i := range w.Colonies {
		total += w.Colonies[i].ResearchPoints
	}
	total *= w.Modifier(ModResearch)
	r.Daily = total
	shares := focusShares(r.Focus)
	for f := range NumFields {
		r.Points[f] += total * shares[f]
		for r.Points[f] >= r.Threshold(f) {
			if !w.breakthrough(f) {
				break
			}
		}
	}
}

// focusShares returns the share of points each field gets: in proportion
// to the focus weights, or evenly when all are zero.
func focusShares(focus [NumFields]float64) [NumFields]float64 {
	var s [NumFields]float64
	sum := 0.0
	for _, v := range focus {
		sum += max(v, 0)
	}
	for f := range NumFields {
		if sum == 0 {
			s[f] = 1 / float64(NumFields)
		} else {
			s[f] = max(focus[f], 0) / sum
		}
	}
	return s
}

// updateEligible marks technologies whose prerequisites became known.
func (w *World) updateEligible() {
	r := &w.Research
	for _, tech := range Techs {
		if r.Known[tech.ID] || r.Eligible[tech.ID] {
			continue
		}
		ok := true
		for _, p := range tech.Requires {
			ok = ok && r.Known[p]
		}
		if ok {
			r.Eligible[tech.ID] = true
			r.EligibleSince[tech.ID] = w.Time
		}
	}
}

// breakthrough makes a breakthrough in field f. It reports false if the
// field has nothing left to discover.
func (w *World) breakthrough(f Field) bool {
	r := &w.Research
	var pool []TechID
	for _, tech := range Techs {
		if tech.Field == f && r.Eligible[tech.ID] {
			if tech.Core {
				pool = []TechID{tech.ID} // lowest eligible core ID wins
				break
			}
			pool = append(pool, tech.ID)
		}
	}
	if len(pool) == 0 {
		return false
	}
	id := pool[0]
	if !Techs[id].Core {
		id = pool[pick(w.rand(), w.drawWeights(f, pool))]
	}
	r.Points[f] -= r.Threshold(f)
	r.Breakthroughs[f]++
	w.learn(id)
	return true
}

// drawWeights returns the draw weight of each technology in pool.
// TODO(M5): leads (temporary weight bonus for one sub-area).
func (w *World) drawWeights(f Field, pool []TechID) []float64 {
	r := &w.Research
	counts := w.KnownInSubArea(f)
	minKnown := math.MaxInt
	if r.Luck == LuckKind {
		for _, id := range pool {
			minKnown = min(minKnown, counts[subAreaIndex(Techs[id])])
		}
	}
	ws := make([]float64, len(pool))
	for i, id := range pool {
		t := &Techs[id]
		wt := t.Weight
		if wt == 0 {
			wt = 1
		}
		if r.Luck != LuckHarsh {
			wt *= 1 + float64(w.Time-r.EligibleSince[id])/float64(Year)
		}
		if r.Luck == LuckKind && counts[subAreaIndex(*t)] == minKnown {
			wt *= kindSubAreaFactor
		}
		ws[i] = wt
	}
	return ws
}

func subAreaIndex(t Tech) int {
	for i, s := range SubAreas[t.Field] {
		if s == t.SubArea {
			return i
		}
	}
	return 0
}

// learn makes technology id known and applies its modifiers.
func (w *World) learn(id TechID) {
	r := &w.Research
	if r.Known[id] {
		return
	}
	r.Known[id] = true
	r.Eligible[id] = false
	t := &Techs[id]
	for _, e := range t.Effects {
		if e.Kind == Modify {
			r.Mods[e.Modifier] += e.Value
		}
	}
	w.event(EventBreakthrough, -1, false, "Breakthrough in %v: %s. %s", t.Field, t.Name, t.Text)
	w.updateEligible()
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

// automateResearch runs the monthly research automation: the policy focus,
// raised for fields that fix a current shortage.
func (w *World) automateResearch() {
	a := &w.Research.Auto
	if a.Mode == Manual {
		return
	}
	target := w.researchPolicy()
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Short[Food] {
			target[Biology] += automationBoost
		}
		if c.PowerSupply < c.PowerDemand {
			target[Physics] += automationBoost
		}
	}
	for f := range target {
		target[f] = min(max(target[f], 0), MaxFocus)
	}
	if a.Mode == Advised {
		a.Proposal = target
		return
	}
	w.Research.Focus = target
}
