package sim

import "fmt"

// PoliticsAutomation takes government actions by policy.
type PoliticsAutomation struct {
	Mode     AutoMode
	Proposal *PoliticalAct // Advised mode: the proposed action
}

// PoliticalAct is an action the automation chose: propaganda for a faction.
type PoliticalAct struct {
	Faction FactionKind
}

func (a PoliticalAct) command() Command { return Propaganda{Faction: a.Faction, Up: true} }

// String describes the act for the UI.
func (a PoliticalAct) String() string { return fmt.Sprintf("propaganda for the %v", a.Faction) }

// Automation thresholds.
const (
	autoStability  = 40  // below this in any colony it calms things down
	autoLoyalty    = 40  // below this for a coalition faction it courts it
	autoMaxFatigue = 0.5 // it leaves factions alone until their fatigue falls below this
	autoMinPower   = 0.05
)

// chooseAct picks the next political action: with unrest anywhere, please
// the least satisfied faction that matters; else court the least loyal
// coalition faction. It skips factions tired of propaganda.
func (w *World) chooseAct() (PoliticalAct, bool) {
	p := &w.Politics
	unrest := false
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c.Stability < autoStability {
			unrest = true
		}
	}
	pick := func(ok func(*Faction) bool, val func(*Faction) float64) (PoliticalAct, bool) {
		var best *Faction
		for i := range p.Factions {
			f := &p.Factions[i]
			if f.Power >= autoMinPower && f.Fatigue < autoMaxFatigue && ok(f) && (best == nil || val(f) < val(best)) {
				best = f
			}
		}
		if best == nil {
			return PoliticalAct{}, false
		}
		return PoliticalAct{Faction: best.Kind}, true
	}
	if unrest {
		if act, ok := pick(func(*Faction) bool { return true }, func(f *Faction) float64 { return f.Satisfaction }); ok {
			return act, true
		}
	}
	return pick(func(f *Faction) bool { return p.InCoalition(f.Kind) && f.Loyalty < autoLoyalty },
		func(f *Faction) float64 { return f.Loyalty })
}

// automatePolitics runs monthly: at most one action a month.
func (w *World) automatePolitics() {
	a := &w.Politics.Auto
	a.Proposal = nil
	if a.Mode == Manual {
		return
	}
	act, ok := w.chooseAct()
	if !ok {
		return
	}
	if a.Mode == Advised {
		a.Proposal = &act
		return
	}
	if err := act.command().apply(w); err == nil {
		w.event(EventLogistics, -1, true, "The government ran %v", act)
	}
}

// SetPoliticsMode sets the political automation mode.
type SetPoliticsMode struct{ Mode AutoMode }

func (c SetPoliticsMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.Politics.Auto.Mode = c.Mode
	return nil
}

// AcceptPoliticsProposal carries out the Advised-mode proposal.
type AcceptPoliticsProposal struct{}

func (AcceptPoliticsProposal) apply(w *World) error {
	a := &w.Politics.Auto
	if a.Proposal == nil {
		return fmt.Errorf("nothing proposed")
	}
	act := *a.Proposal
	a.Proposal = nil
	return act.command().apply(w)
}
