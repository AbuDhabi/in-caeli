package sim

// UnrestStage is how unruly a colony is. See
// docs/design/politics.md#stability.
type UnrestStage uint8

const (
	Calm UnrestStage = iota
	Strikes
	Riots
	Insurgency
	Anarchy

	NumUnrestStages
)

var unrestNames = [NumUnrestStages]string{"calm", "strikes", "riots", "insurgency", "anarchy"}

func (u UnrestStage) String() string { return unrestNames[u] }

// unrestLevels are the stability below which each stage starts.
var unrestLevels = [NumUnrestStages]float64{Strikes: 50, Riots: 35, Insurgency: 20, Anarchy: 10}

// unrestOutput is the share of normal output a colony makes in each stage.
var unrestOutput = [NumUnrestStages]float64{1, 0.9, 0.75, 0.5, 0.3}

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

// StabilityWord returns stability s in a word.
func StabilityWord(s float64) string {
	switch {
	case s >= 75:
		return "placid"
	case s >= unrestLevels[Strikes]:
		return "orderly"
	}
	return stageFor(s).String()
}

// Cause is one line of a stability or loyalty breakdown.
type Cause struct {
	Name  string
	Value float64
}

// Stability weights and limits.
const (
	livingWeight        = 80   // stability from full living conditions
	policing            = 5    // stability from fortifications
	riotWreck           = 0.05 // chance that riots destroy a facility, a month
	indulgenceStability = 10   // most stability gained from a surplus of indulgences
	warStability        = 5    // stability lost per war, at most two wars' worth
	blockadeStability   = 20   // stability lost by a blockaded colony
)

// StabilityBreakdown returns the parts of colony c's stability target.
// They sum to the target before it is clamped to 0 to 100.
func (w *World) StabilityBreakdown(c *Colony) []Cause {
	parts := []Cause{
		{"living conditions", livingWeight},
		{"policing", w.policing(c)},
	}
	if s := fullSurplus(w.Met(c, JobIndulgences)); s > 0 {
		parts = append(parts, Cause{"indulgence surplus", indulgenceStability * s})
	}
	if v := hierarchyOrder * w.trait(c, Hierarchy); v != 0 {
		parts = append(parts, Cause{"their sense of rank", v})
	}
	if n := w.Wars(); n > 0 {
		parts = append(parts, Cause{"at war", -min(warStability*float64(n), 2*warStability)})
	}
	if c.Blockaded {
		v := -float64(blockadeStability)
		if w.Research.Known[TechDistributedCommand] {
			v = -blockadePrepared
		}
		parts = append(parts, Cause{"blockade", v})
	}
	if c.Uprising != nil {
		parts = append(parts, Cause{"machine uprising", -uprisingStability})
	}
	if c.CivilWar != nil {
		parts = append(parts, Cause{"civil war", -civilWarStability})
	}
	if s := w.coupShockOf(c.NextCoup); s > 0 {
		parts = append(parts, Cause{"coup", -s})
	}
	capital := w.Capital()
	seat := capital != nil && c.ID == capital.ID
	if s := w.coupShockOf(w.Central.NextCoup); s > 0 && seat {
		parts = append(parts, Cause{"coup in the central government", -s})
	}
	if w.Research.Known[TechMediaAnalytics] {
		parts = append(parts, Cause{Techs[TechMediaAnalytics].Name, mediaStability})
	}
	protected, exploited := w.biospheres()
	if protected > 0 {
		parts = append(parts, Cause{"protected biospheres", float64(min(protected, biosphereMax))})
	}
	if exploited > 0 && !w.Research.Known[TechGeneDrives] {
		parts = append(parts, Cause{"exploited biospheres", -float64(min(exploited, biosphereMax))})
	}
	for p := range NumPolicies {
		v := Policies[p].Stability
		if seat {
			v += Policies[p].SeatStability
		}
		if v != 0 && w.policyOn(p) {
			parts = append(parts, Cause{p.String(), v})
		}
	}
	w.scaleUnrest(parts)
	if short := 1 - w.living(c); short > 0 { // difficulty does not scale it
		parts = append(parts, Cause{"unmet needs", -livingWeight * short})
	}
	return parts
}

// scaleUnrest multiplies the negative parts by the unrest difficulty.
func (w *World) scaleUnrest(parts []Cause) {
	for i := range parts {
		if parts[i].Value < 0 {
			parts[i].Value *= unrestFactors[w.Unrest]
		}
	}
}

// target returns the sum of parts, clamped to 0 to 100.
func target(parts []Cause) float64 {
	t := 0.0
	for _, p := range parts {
		t += p.Value
	}
	return min(max(t, 0), 100)
}

// StabilityTarget returns the sum of the breakdown, clamped to 0 to 100.
func (w *World) StabilityTarget(c *Colony) float64 { return target(w.StabilityBreakdown(c)) }

// stabilityPull is the share of the gap to its target stability closes each month.
const stabilityPull = 0.3

// stabilityStep runs monthly: it moves each player colony's stability toward
// its target and sets its unrest stage.
func (w *World) stabilityStep() {
	restorative := w.Research.Known[TechRestorativeJustice]
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Population() == 0 || c.Outpost {
			continue // empty, or a stranded crew: no stability to lose
		}
		change := stabilityPull * (w.StabilityTarget(c) - c.Stability)
		if change > 0 && restorative {
			change *= restorativePull
		}
		c.Stability += change
		old := c.Unrest
		c.Unrest = stageFor(c.Stability)
		if c.Unrest > old {
			w.event(EventUnrest, c.ID, false, "%s: %v", c.Name, c.Unrest)
		}
		if c.Unrest >= Riots && !restorative {
			w.riotDamage(c)
		}
	}
}

// riotDamage has rioters destroy a random facility of c now and then.
func (w *World) riotDamage(c *Colony) {
	if t, ok := w.wreckOne(c, riotWreck); ok {
		w.event(EventDisaster, c.ID, false, "%s: rioters destroyed the %v", c.Name, t)
	}
}
