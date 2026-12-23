package sim

import (
	"fmt"
	"slices"
)

// Government actions. They cost nothing; their consequences are the price.
// Repeating an action on the same target within about a year works less
// and costs more: each action adds 1 to the target's fatigue, which wears
// off at fatigueDecay a month. See docs/design/politics.md#government-actions.
const (
	propagandaShift  = 15.0 // satisfaction, at fatigue 0
	favoritismAnger  = 2.0  // loyalty other factions lose when one is pleased
	smearAnger       = 5.0  // loyalty a smeared faction loses
	suppressTime     = Year
	suppressAnger    = 20.0 // satisfaction and loyalty a suppressed faction loses
	reformStep       = 25.0 // reform progress per push, at fatigue 0
	reformAnger      = 5.0  // loyalty lost by factions with less power under the target form
	replaceAnger     = 10.0 // loyalty coalition factions lose when the leader is replaced
	fatigueDecay     = 1.0 / 12
	numCandidates    = 3
	coupLoyalty      = 35 // a military less loyal than this may stage a coup
	reformCoupFactor = 1  // coup chance grows by this times reform progress (0 to 1)
)

// effect is how well an action works at fatigue f.
func effect(f float64) float64 { return 1 / (1 + f) }

// backlash is how much worse an action's side effects are at fatigue f.
func backlash(f float64) float64 { return 1 + f }

func (p *Politics) faction(k FactionKind) (*Faction, error) {
	if !p.Active() || k >= NumFactionKinds {
		return nil, fmt.Errorf("no faction %d", k)
	}
	return &p.Factions[k], nil
}

// loseLoyalty lowers faction f's loyalty by d, at least to 0.
func (f *Faction) loseLoyalty(d float64) { f.Loyalty = min(max(f.Loyalty-d, 0), 100) }

// Propaganda raises (Up) or lowers a faction's satisfaction. Pleasing one
// faction makes the others resent the favoritism; smearing one costs its
// loyalty.
type Propaganda struct {
	Faction FactionKind
	Up      bool
}

func (c Propaganda) apply(w *World) error {
	p := &w.Politics
	f, err := p.faction(c.Faction)
	if err != nil {
		return err
	}
	d := w.PropagandaShift() * effect(f.Fatigue)
	side := backlash(f.Fatigue)
	if c.Up {
		for k := range p.Factions {
			if o := &p.Factions[k]; o.Kind != f.Kind {
				o.loseLoyalty(w.FavoritismAnger() * side)
			}
		}
	} else {
		d = -d
		f.loseLoyalty(smearAnger * side)
	}
	f.Satisfaction = min(max(f.Satisfaction+d, 0), 100)
	f.Fatigue++
	return nil
}

// Suppress halves a faction's power for a year and costs its satisfaction
// and loyalty.
type Suppress struct{ Faction FactionKind }

func (c Suppress) apply(w *World) error {
	p := &w.Politics
	f, err := p.faction(c.Faction)
	if err != nil {
		return err
	}
	side := backlash(f.Fatigue)
	f.Suppressed = w.Time + suppressTime
	f.Satisfaction = max(f.Satisfaction-suppressAnger*side, 0)
	f.loseLoyalty(suppressAnger * side)
	f.Fatigue++
	w.updateFactionSizes()
	return nil
}

// Reform pushes the government toward another form. Four pushes in a row
// toward the same form change it; switching targets starts over. Factions
// that would lose power under the new form lose loyalty, and a running
// reform makes a coup more likely.
type Reform struct{ Form GovForm }

func (c Reform) apply(w *World) error {
	p := &w.Politics
	g := &p.Government
	if !p.Active() || c.Form >= NumGovForms || c.Form == g.Form {
		return fmt.Errorf("bad reform target %d", c.Form)
	}
	if g.Reform != c.Form {
		g.Reform, g.Progress = c.Form, 0
	}
	side := backlash(g.Fatigue)
	for _, k := range p.ReformLosers(c.Form) {
		p.Factions[k].loseLoyalty(reformAnger * side)
	}
	g.Progress += w.ReformStep() * effect(g.Fatigue)
	g.Fatigue++
	if g.Progress >= 100 {
		w.changeRegime(c.Form, "reforms")
	}
	return nil
}

// ReformLosers returns the factions with less power under form to than
// under the current form.
func (p *Politics) ReformLosers(to GovForm) []FactionKind {
	var ks []FactionKind
	for k := range NumFactionKinds {
		if formPower[to][k] < formPower[p.Government.Form][k] {
			ks = append(ks, k)
		}
	}
	return ks
}

// ReplaceLeader installs one of the candidates. The coalition loses
// loyalty over the change.
type ReplaceLeader struct{ Candidate int }

func (c ReplaceLeader) apply(w *World) error {
	p := &w.Politics
	if !p.Active() || c.Candidate < 0 || c.Candidate >= len(p.Candidates) {
		return fmt.Errorf("no candidate %d", c.Candidate)
	}
	g := &p.Government
	side := backlash(g.Fatigue)
	for _, k := range p.Coalition() {
		p.Factions[k].loseLoyalty(replaceAnger * side)
	}
	g.Fatigue++
	l := p.Candidates[c.Candidate]
	l.Since = w.Time
	g.Leader = l
	p.Candidates = slices.Delete(p.Candidates, c.Candidate, c.Candidate+1)
	p.Candidates = append(p.Candidates, w.newLeader())
	w.updateSupport()
	w.event(EventLeaderChange, -1, false, "The government appointed a new leader: %s", describeLeader(l))
	return nil
}
