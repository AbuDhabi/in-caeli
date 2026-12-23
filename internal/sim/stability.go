package sim

// UnrestStage is how unruly a colony is. See docs/design/politics.md.
type UnrestStage uint8

const (
	Calm UnrestStage = iota
	Strikes
	Riots
	Insurgency
	SecessionStage

	NumUnrestStages
)

var unrestNames = [NumUnrestStages]string{"calm", "strikes", "riots", "insurgency", "secession"}

func (u UnrestStage) String() string { return unrestNames[u] }

// unrestLevels are the stability below which each stage starts.
var unrestLevels = [NumUnrestStages]float64{Strikes: 50, Riots: 35, Insurgency: 20, SecessionStage: 10}

// unrestOutput is the share of normal output a colony makes in each stage.
var unrestOutput = [NumUnrestStages]float64{1, 0.9, 0.75, 0.5, 0.3}

// unrestSafety is the safety need met in each stage.
var unrestSafety = [NumUnrestStages]float64{1, 0.95, 0.7, 0.4, 0.2}

// stageFor returns the unrest stage at stability s.
func stageFor(s float64) UnrestStage {
	st := Calm
	for k := Strikes; k < NumUnrestStages; k++ {
		if s < unrestLevels[k] {
			st = k
		}
	}
	return st
}

// StabilityPart is one line of a stability breakdown.
type StabilityPart struct {
	Name  string
	Value float64
}

// Stability weights and limits.
const (
	factionWeight     = 0.5 // of faction satisfaction (0 to 100)
	livingWeight      = 0.5 // of living conditions (0 to 100)
	policingPer       = 2.0 // stability per defense installation
	policingMax       = 10
	colonyDistrust    = 5   // colonies far from the capital start less loyal; an administrative center prevents it
	disloyalLevel     = 50  // factions less loyal than this weigh on stability
	disloyalWeight    = 0.2 // stability lost per point of size-weighted disloyalty
	warStability      = 5   // stability lost per war, at most two wars' worth
	blockadeStability = 20  // stability lost by a blockaded colony
)

// StabilityBreakdown returns the parts of colony c's stability target.
// They sum to the target before it is clamped to 0 to 100.
func (w *World) StabilityBreakdown(c *Colony) []StabilityPart {
	p := &w.Politics
	sat := 0.0
	for _, f := range p.Factions {
		sat += f.Satisfaction * f.Size
	}
	living := 0.0
	if len(c.Pops) > 0 {
		for i, v := range c.Pops[0].Needs {
			if i != NeedSafety { // safety comes from stability itself
				living += v
			}
		}
		living /= float64(NumNeeds - 1)
	}
	parts := []StabilityPart{
		{"faction satisfaction", factionWeight * sat},
		{"living conditions", livingWeight * 100 * living},
		{"policing", w.policing(c)},
	}
	if p.Active() {
		disloyal := 0.0
		for _, f := range p.Factions {
			disloyal += f.Size * max(0, disloyalLevel-f.Loyalty)
		}
		if disloyal > 0 {
			parts = append(parts, StabilityPart{"disloyal factions", -disloyalWeight * disloyal})
		}
	}
	if n := w.Wars(); n > 0 {
		parts = append(parts, StabilityPart{"at war", -min(warStability*float64(n), 2*warStability)})
	}
	if c.Blockaded {
		v := -float64(blockadeStability)
		if w.Research.Known[TechDistributedCommand] {
			v = -blockadePrepared
		}
		parts = append(parts, StabilityPart{"blockade", v})
	}
	if c.Uprising != nil {
		parts = append(parts, StabilityPart{"machine uprising", -uprisingStability})
	}
	if w.policyOn(PolicyMobilization) {
		parts = append(parts, StabilityPart{"total mobilization", -mobilizationStability})
	}
	if c != w.capital() {
		if c.Count(AdminCenter, 0) == 0 {
			parts = append(parts, StabilityPart{"distance from the capital", -colonyDistrust})
		}
		if w.policyOn(PolicyFederation) {
			parts = append(parts, StabilityPart{"federation", federationBonus})
		}
	}
	if w.policyOn(PolicySocialCredit) {
		parts = append(parts, StabilityPart{"social credit", socialCreditBonus})
	}
	for _, tr := range p.Government.Leader.Traits {
		if tr == Corrupt && w.CorruptionHurts() {
			parts = append(parts, StabilityPart{"corrupt leader", -5})
		}
	}
	for i := range parts {
		if parts[i].Value < 0 {
			parts[i].Value *= unrestFactors[w.Unrest]
		}
	}
	return parts
}

// StabilityTarget returns the sum of the breakdown, clamped to 0 to 100.
func (w *World) StabilityTarget(c *Colony) float64 {
	t := 0.0
	for _, part := range w.StabilityBreakdown(c) {
		t += part.Value
	}
	return min(max(t, 0), 100)
}

// stabilityPull is the share of the gap to its target stability closes each month.
const stabilityPull = 0.3

// stabilityStep moves each player colony's stability toward its target and
// sets its unrest stage.
func (w *World) stabilityStep() {
	restorative := w.Research.Known[TechRestorativeJustice]
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Population() == 0 {
			continue // empty: no stability to lose
		}
		change := stabilityPull * (w.StabilityTarget(c) - c.Stability)
		if change > 0 && restorative {
			change *= restorativePull
		}
		c.Stability += change
		old := c.Unrest
		c.Unrest = stageFor(c.Stability)
		if c.Unrest > old {
			w.event(EventUnrest, c.ID, false, "%s: %v (stability %.0f)", c.Name, c.Unrest, c.Stability)
		}
		if c.Unrest >= Riots && !restorative {
			c.riotDamage(w)
		}
	}
}

// outputFactor is the share of normal output colony c makes under unrest,
// and without what the machines of an uprising hold.
func (c *Colony) outputFactor() float64 {
	f := unrestOutput[c.Unrest]
	if c.Uprising != nil {
		f *= 1 - c.Uprising.Held
	}
	return f
}

// safety is the safety need met in colony c.
func (c *Colony) safety() float64 { return unrestSafety[c.Unrest] }

// riotDamage destroys one unit of the colony's most numerous facility type
// (never the last one).
func (c *Colony) riotDamage(w *World) {
	best := -1
	for i, f := range c.Facilities {
		if f.Count > 1 && (best < 0 || f.Count > c.Facilities[best].Count) {
			best = i
		}
	}
	if best < 0 {
		return
	}
	f := &c.Facilities[best]
	f.Count--
	w.event(EventUnrest, c.ID, false, "%s: rioters destroyed a %s", c.Name, ItemName(f.Type, f.Product))
}
