package sim

import "fmt"

// Influence income and action costs, in influence points.
const (
	incomeFromFactions = 10.0 // per month at full influence over every faction
	incomeFromGov      = 5.0  // per month at full influence over the government
	swayCost           = 10.0
	swayGain           = 10.0
	propagandaCost     = 5.0
	propagandaShift    = 15.0
	backLeaderCost     = 15.0
	backLeaderGain     = 10.0
	suppressCost       = 20.0
	suppressTime       = Year
	suppressAnger      = 20.0
	coupCost           = 60.0
	reformCost         = 40.0
	reformStep         = 25.0
)

// InfluenceIncome returns the cabal's monthly influence income: from the
// factions it influences, weighted by their power, and from the government.
func (w *World) InfluenceIncome() float64 {
	p := &w.Politics
	in := 0.0
	for _, f := range p.Factions {
		in += incomeFromFactions * f.Power * f.Influence / 100
	}
	return in + incomeFromGov*p.Government.Influence/100
}

// spend takes cost influence points, or fails.
func (p *Politics) spend(cost float64) error {
	if !p.Active() {
		return fmt.Errorf("no politics in this game")
	}
	if p.Points < cost {
		return fmt.Errorf("needs %.0f influence, the cabal has %.0f", cost, p.Points)
	}
	p.Points -= cost
	return nil
}

func (p *Politics) faction(k FactionKind) (*Faction, error) {
	if !p.Active() || k >= NumFactionKinds {
		return nil, fmt.Errorf("no faction %d", k)
	}
	return &p.Factions[k], nil
}

// SwayCost returns the cost to sway faction k: more for factions the cabal
// already controls.
func (p *Politics) SwayCost(k FactionKind) float64 { return swayCost + p.Factions[k].Influence/5 }

// Sway raises cabal influence over a faction.
type Sway struct{ Faction FactionKind }

func (c Sway) apply(w *World) error {
	p := &w.Politics
	f, err := p.faction(c.Faction)
	if err != nil {
		return err
	}
	if err := p.spend(p.SwayCost(c.Faction)); err != nil {
		return err
	}
	f.Influence = min(f.Influence+swayGain, 100)
	return nil
}

// Propaganda raises (Up) or lowers a faction's satisfaction.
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
	if err := p.spend(propagandaCost); err != nil {
		return err
	}
	d := propagandaShift
	if !c.Up {
		d = -d
	}
	f.Satisfaction = min(max(f.Satisfaction+d, 0), 100)
	return nil
}

// BackLeader raises the coalition's support for the current leader.
type BackLeader struct{}

func (BackLeader) apply(w *World) error {
	p := &w.Politics
	if err := p.spend(backLeaderCost); err != nil {
		return err
	}
	g := &p.Government
	g.Support = min(g.Support+backLeaderGain, 100)
	return nil
}

// Suppress halves a faction's power for a year and angers it.
type Suppress struct{ Faction FactionKind }

func (c Suppress) apply(w *World) error {
	p := &w.Politics
	f, err := p.faction(c.Faction)
	if err != nil {
		return err
	}
	if err := p.spend(suppressCost); err != nil {
		return err
	}
	f.Suppressed = w.Time + suppressTime
	f.Satisfaction = max(f.Satisfaction-suppressAnger, 0)
	w.updateFactionSizes()
	return nil
}

// CoupChance returns the chance an engineered coup succeeds: the cabal's
// hold on the military against the coalition's support for the leader.
func (p *Politics) CoupChance() float64 {
	return min(max(p.Factions[MilitaryFaction].Influence/100*(1-p.Government.Support/150), 0), 1)
}

// Coup tries to replace the government with a junta the cabal controls.
type Coup struct{}

func (Coup) apply(w *World) error {
	p := &w.Politics
	if err := p.spend(coupCost); err != nil {
		return err
	}
	if w.rand().Float64() < p.CoupChance() {
		w.changeRegime(Junta, "a coup engineered by the cabal", 80)
		return nil
	}
	mil := &p.Factions[MilitaryFaction]
	mil.Influence = max(mil.Influence-30, 0)
	p.Government.Influence = max(p.Government.Influence-20, 0)
	w.event(EventRegimeChange, -1, false, "A coup failed. The plotters were arrested; the government suspects a hidden hand.")
	return nil
}

// Reform pushes the government toward another form. Four reforms in a row
// toward the same form change it; switching targets starts over.
type Reform struct{ Form GovForm }

func (c Reform) apply(w *World) error {
	p := &w.Politics
	g := &p.Government
	if c.Form >= NumGovForms || c.Form == g.Form {
		return fmt.Errorf("bad reform target %d", c.Form)
	}
	if err := p.spend(reformCost); err != nil {
		return err
	}
	if g.Reform != c.Form {
		g.Reform, g.Progress = c.Form, 0
	}
	g.Progress += reformStep
	if g.Progress >= 100 {
		w.changeRegime(c.Form, "reforms", g.Influence)
	}
	return nil
}
