package sim

import "slices"

// AutoMode is how much a management area runs by itself.
type AutoMode uint8

const (
	Manual    AutoMode = iota // nothing happens without player orders
	Advised                   // the game proposes, the player confirms
	Automatic                 // the game acts under the policy

	numAutoModes
)

var autoModeNames = [...]string{"manual", "advised", "automatic"}

func (m AutoMode) String() string { return autoModeNames[m] }

// maxAutoBuild is the longest automation spends on one facility.
const maxAutoBuild = 50 * 365.25 // days

// automate runs the daily construction automation for colony c: one
// facility at a time, when nothing else is queued.
func (w *World) automate(c *Colony) {
	if c.Silent != nil && c.Owner == 0 {
		c.Construction = Automatic // nobody can give orders: it builds a relay itself
	}
	if c.Construction == Manual || c.Uprising != nil || c.CivilWar != nil {
		return
	}
	c.Proposals = c.Proposals[:0]
	t, ok := w.chooseBuild(c)
	switch {
	case !ok:
	case c.Construction == Advised:
		c.Proposals = append(c.Proposals, BuildItem{Type: t})
	default:
		c.Queue = append(c.Queue, BuildItem{Type: t})
		w.event(EventAutoBuild, c.ID, true, "%s: queued %v", c.Name, t)
	}
}

// chooseBuild returns the first facility automation wants at colony c, if
// any. It leaves worlds with native life as they are, which terraforming
// kills. It never builds automated factories and research labs, which can rise
// up, nor propulsion lasers and ships: those are the player's.
func (w *World) chooseBuild(c *Colony) (FacilityType, bool) {
	if len(c.Queue) > 0 {
		return 0, false
	}
	b := &w.Bodies[c.Body]
	for _, x := range []struct {
		t     FacilityType
		wants bool
	}{
		{Relay, w.lacksRelay(c)},
		{Processor, b.Biosphere < Microbial && w.HabitabilityAtTargets(c) > w.Habitability(c)},
		{Shipyard, true},
		{Refinery, true},
		{AutomatedMine, true},
		{Fortifications, true},
		{DefenseLaser, true},
		{Munitions, true},
		{FieldGenerator, w.radiationHurts(b, w.speciesNeeds(c.Species))},
	} {
		if x.wants && w.FacilityAvailable(x.t) && w.SuitsSite(c, x.t) == nil && w.BuildDays(c, x.t) <= maxAutoBuild {
			return x.t, true
		}
	}
	return 0, false
}

// lacksRelay reports whether colony c should build a relay for its system:
// one is enough, and the player's capital needs none.
func (w *World) lacksRelay(c *Colony) bool {
	sys := w.SystemOf(c.Body)
	if capital := w.Capital(); c.Owner == 0 && capital != nil && w.SystemOf(capital.Body) == sys {
		return false
	}
	return !slices.ContainsFunc(w.Colonies, func(o Colony) bool {
		return o.Owner == c.Owner && w.SystemOf(o.Body) == sys &&
			(o.Has(Relay) || slices.ContainsFunc(o.Queue, func(it BuildItem) bool { return it.Builds(Relay) }))
	})
}

// radiationHurts reports whether radiation costs b habitability for a species
// with needs n that a magnetic field would save.
func (w *World) radiationHurts(b *Body, n Needs) bool {
	c := w.conditions(b, n)
	return !b.Shielded() && c.Radiation > 0 && c.Habitability() > 0
}
