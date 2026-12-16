package sim

import "fmt"

// PoliticsAutomation spends influence by policy.
type PoliticsAutomation struct {
	Mode     AutoMode
	Proposal *PoliticalAct // Advised mode: the proposed action
}

// PoliticalAct is an action the automation chose.
type PoliticalAct struct {
	Kind    ActKind
	Faction FactionKind
}

// ActKind is an automatable political action.
type ActKind uint8

const (
	ActPropaganda ActKind = iota
	ActBackLeader
	ActSway
)

func (a PoliticalAct) command() Command {
	switch a.Kind {
	case ActPropaganda:
		return Propaganda{Faction: a.Faction, Up: true}
	case ActBackLeader:
		return BackLeader{}
	default:
		return Sway{Faction: a.Faction}
	}
}

// String describes the act for the UI.
func (a PoliticalAct) String() string {
	switch a.Kind {
	case ActPropaganda:
		return fmt.Sprintf("propaganda for the %v", a.Faction)
	case ActBackLeader:
		return "back the leader"
	default:
		return fmt.Sprintf("sway the %v", a.Faction)
	}
}

// Automation thresholds.
const (
	autoReserve   = 20 // influence points the automation never spends
	autoStability = 40 // below this in any colony it calms things down
	autoSupport   = 40 // below this it backs the leader
	autoMaxSway   = 80 // it sways factions only up to this influence
	autoMinPower  = 0.05
)

// chooseAct picks the next political action: calm unrest first, then keep
// the leader in place, then extend control over the coalition.
func (w *World) chooseAct() (PoliticalAct, float64, bool) {
	p := &w.Politics
	unrest := false
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c.Stability < autoStability {
			unrest = true
		}
	}
	if unrest {
		best, ok := FactionKind(0), false
		for _, f := range p.Factions {
			if f.Power >= autoMinPower && (!ok || f.Satisfaction < p.Factions[best].Satisfaction) {
				best, ok = f.Kind, true
			}
		}
		if ok {
			return PoliticalAct{Kind: ActPropaganda, Faction: best}, propagandaCost, true
		}
	}
	if p.Government.Support < autoSupport {
		return PoliticalAct{Kind: ActBackLeader}, backLeaderCost, true
	}
	for _, k := range p.Coalition() {
		if p.Factions[k].Influence < autoMaxSway {
			return PoliticalAct{Kind: ActSway, Faction: k}, p.SwayCost(k), true
		}
	}
	// With influence to spare, reach beyond the coalition: the most powerful
	// faction first, for when the coalition changes.
	if p.Points > MaxPoints/2 {
		best, ok := FactionKind(0), false
		for _, f := range p.Factions {
			if f.Power >= autoMinPower && f.Influence < autoMaxSway && (!ok || f.Power > p.Factions[best].Power) {
				best, ok = f.Kind, true
			}
		}
		if ok {
			return PoliticalAct{Kind: ActSway, Faction: best}, p.SwayCost(best), true
		}
	}
	return PoliticalAct{}, 0, false
}

// automatePolitics runs monthly: one action per month, keeping a reserve.
func (w *World) automatePolitics() {
	a := &w.Politics.Auto
	a.Proposal = nil
	if a.Mode == Manual {
		return
	}
	act, cost, ok := w.chooseAct()
	if !ok || w.Politics.Points-cost < autoReserve {
		return
	}
	if a.Mode == Advised {
		a.Proposal = &act
		return
	}
	if err := act.command().apply(w); err == nil {
		w.event(EventLogistics, -1, true, "The cabal used its influence: %v", act)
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
