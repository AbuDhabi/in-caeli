package sim

import (
	"math"
	"math/rand/v2"
	"slices"
)

// Research rates and thresholds. See docs/design/technology.md.
const (
	LabPoints       = 10.0   // research points per lab per day at full staff and power
	SchoolPoints    = 1.0    // research points per school per day; see World.SchoolPoints
	BaseThreshold   = 270000 // points for a field's first breakthrough
	ThresholdGrowth = 1.30   // each breakthrough raises the field's threshold by this factor
	MaxFocus        = 10     // focus weights run from 0 to MaxFocus
	automationBoost = 2      // focus added to a field that fixes a shortage
	missBonus       = 0.25   // unlock chance added per miss beyond non-core unlocks
)

// TechLuck is the difficulty.tech_luck setting.
type TechLuck uint8

const (
	LuckNormal TechLuck = iota // 50% base unlock chance
	LuckHarsh                  // 35%
	LuckKind                   // 65%
	LuckAll                    // 100%: every technology unlocks
)

// baseChance is the unlock chance of a non-core technology before the miss
// bonus, by tech luck.
var baseChance = [...]float64{LuckNormal: 0.5, LuckHarsh: 0.35, LuckKind: 0.65, LuckAll: 1}

// Research is the player's research state.
type Research struct {
	Focus         [NumFields]float64 // 0 to MaxFocus; all zero splits evenly
	Points        [NumFields]float64 // accumulated toward the next breakthrough
	Breakthroughs [NumFields]int
	Known         [NumTechs]bool
	Missed        [NumTechs]bool // rolled for and lost for good
	Forgotten     [NumTechs]bool // lost to knowledge decay; relearned without a roll
	Luck          TechLuck
	Auto          ResearchAutomation
	Mods          [NumModifiers]float64 // combined Modify effects of known technologies, a share; see combineModifiers
	Daily         float64               // research points of the last day
	Learned       []TechID              // known technologies in the order learned
	LowMonths     int                   // months in a row with research below decayFloor
}

// ResearchAutomation sets research focus by policy.
type ResearchAutomation struct {
	Mode     AutoMode
	Policy   [NumFields]float64 // preferred focus, 0 to MaxFocus
	Proposal [NumFields]float64 // Advised mode: the focus the game proposes
}

// Threshold returns the points needed for the next breakthrough in f.
func (r *Research) Threshold(f Field) float64 {
	return BaseThreshold * math.Pow(ThresholdGrowth, float64(r.Breakthroughs[f]))
}

// Modifier returns the multiplier for m from known technologies and the
// policies that are on. Percentages multiply (decision, human).
func (w *World) Modifier(m Modifier) float64 {
	f := 1 + w.Research.Mods[m]
	if w.policyOn(PolicySafety) {
		// Safety regulation keeps only part of the dangerous technologies' bonuses.
		for _, d := range dangerous {
			if !w.Research.Known[d.Tech] {
				continue
			}
			for _, e := range Techs[d.Tech].Effects {
				if e.Kind == Modify && e.Modifier == m {
					f *= (1 + safetyBonus*e.Value) / (1 + e.Value)
				}
			}
		}
	}
	return f * w.policyFactor(m)
}

// FacilityAvailable reports whether facility type t can be built: a
// technology that unlocks it is known, or none does and it is not kit-only.
// Compact relays replace relay stations once long coherence is known.
func (w *World) FacilityAvailable(t FacilityType) bool {
	if t == RelayStation && w.longCoherence() {
		return false
	}
	locked := Facilities[t].KitOnly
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
	total := 0.0
	for i := range w.Colonies {
		total += w.Colonies[i].ResearchPoints
	}
	total *= w.ResearchModifier()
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
	if w.longCoherence() {
		w.convertRelays()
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

// next returns the first technology in f's line that is neither known nor
// missed.
func (r *Research) next(f Field) (TechID, bool) {
	for _, id := range Lines[f] {
		if !r.Known[id] && !r.Missed[id] {
			return id, true
		}
	}
	return 0, false
}

// UnlockChance returns the chance that the next non-core technology rolled
// for unlocks: the base chance for the tech luck, plus missBonus for each
// miss beyond the non-core technologies unlocked, in all fields. It is 1
// when a miss would leave fewer technologies known than missed, so at
// least half of the technologies reached are known.
func (r *Research) UnlockChance() float64 {
	known, hits, missed := 0, 0, 0
	for id := range NumTechs {
		if r.Known[id] {
			known++
			if !Techs[id].Core {
				hits++
			}
		}
		if r.Missed[id] {
			missed++
		}
	}
	if missed >= known {
		return 1
	}
	return min(1, baseChance[r.Luck]+missBonus*float64(max(0, missed-hits)))
}

// breakthrough makes a breakthrough in field f: the next technology in its
// line is learned if it is core or was forgotten, and otherwise rolled for;
// a failed roll misses it for good. It reports false if the line is done.
func (w *World) breakthrough(f Field) bool {
	r := &w.Research
	id, ok := r.next(f)
	if !ok {
		return false
	}
	r.Points[f] -= r.Threshold(f)
	r.Breakthroughs[f]++
	if Techs[id].Core || r.Forgotten[id] || w.rand().Float64() < r.UnlockChance() {
		w.learn(id)
		return true
	}
	r.Missed[id] = true
	w.event(EventBreakthrough, -1, false, "Research in %v hit a dead end. Some other discovery may come of it.", f)
	return true
}

// StartingTechs are known from the start: the first core technology of
// each field's line, so ships can be built before the first breakthrough.
var StartingTechs = []TechID{TechEntanglementRelay, TechOrbitalAssembly, TechAutonomousProbes,
	TechXenobiology, TechPlanetaryAdministration, TechKineticInterceptors}

// grantStartingTechs makes the starting technologies known without
// breakthrough events or counting as breakthroughs.
func (w *World) grantStartingTechs() {
	r := &w.Research
	for _, id := range StartingTechs {
		if r.Known[id] {
			continue
		}
		r.Known[id] = true
		r.Learned = append(r.Learned, id)
	}
	r.combineModifiers()
}

// combineModifiers recomputes the modifiers from the known technologies.
// Percentages multiply: +20% twice is +44%, -50% twice is -75%. Detection
// range counts steps, which add up.
func (r *Research) combineModifiers() {
	r.Mods = [NumModifiers]float64{}
	for id, known := range r.Known {
		if !known {
			continue
		}
		for _, e := range Techs[id].Effects {
			switch {
			case e.Kind != Modify:
			case e.Modifier == ModDetection:
				r.Mods[e.Modifier] += e.Value
			default:
				r.Mods[e.Modifier] = (1+r.Mods[e.Modifier])*(1+e.Value) - 1
			}
		}
	}
}

// learn makes technology id known and applies its modifiers.
func (w *World) learn(id TechID) {
	r := &w.Research
	if r.Known[id] {
		return
	}
	r.Known[id] = true
	r.Forgotten[id] = false
	r.Learned = append(r.Learned, id)
	t := &Techs[id]
	r.combineModifiers()
	if id == TechRadioprotectiveGenes || id == TechPantropy {
		w.rateBodies()
	}
	w.event(EventBreakthrough, -1, false, "Breakthrough in %v: %s. %s", t.Field, t.Name, t.Text)
}

// Knowledge decay. See docs/design/technology.md#knowledge-decay.
const (
	decayFloor      = 200 // research points a day below which knowledge decays
	decayAfter      = 60  // months of low research before the first loss
	decayEveryMonth = 24  // months between losses after that
)

// knowledgeDecay runs monthly: after years of too little research, the
// polity forgets its most recently learned technology.
func (w *World) knowledgeDecay() {
	r := &w.Research
	if r.Daily >= decayFloor {
		r.LowMonths = 0
		return
	}
	r.LowMonths++
	if n := r.LowMonths - decayAfter; n >= 0 && n%decayEveryMonth == 0 && len(r.Learned) > 0 {
		w.forget(r.Learned[len(r.Learned)-1])
	}
}

// forget makes technology id unknown again, with its effects. The next
// breakthrough in its field relearns it without a roll.
func (w *World) forget(id TechID) {
	r := &w.Research
	if !r.Known[id] {
		return
	}
	r.Known[id] = false
	r.Forgotten[id] = true
	r.Learned = slices.DeleteFunc(r.Learned, func(t TechID) bool { return t == id })
	t := &Techs[id]
	r.combineModifiers()
	if id == TechRadioprotectiveGenes || id == TechPantropy {
		w.rateBodies()
	}
	w.event(EventForgotten, -1, false, "Knowledge lost: %s. Too little research kept it alive.", t.Name)
}

// automateResearch runs the monthly research automation: the policy focus,
// raised for fields that fix a current shortage.
func (w *World) automateResearch() {
	a := &w.Research.Auto
	if a.Mode == Manual {
		return
	}
	target := a.Policy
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
