package sim

import (
	"errors"
	"fmt"
	"slices"
)

// Command is a player action. The client never changes World directly; it
// passes commands to World.Apply, which validates and applies them at once,
// also while paused. It refuses orders to what is out of contact (contact.go).
type Command interface {
	apply(w *World) error
}

func (w *World) colony(id ColonyID) (*Colony, error) {
	if id < 0 || int(id) >= len(w.Colonies) {
		return nil, fmt.Errorf("unknown colony %d", id)
	}
	if w.Colonies[id].Owner != 0 {
		return nil, fmt.Errorf("%s is no longer ours", w.Colonies[id].Name)
	}
	return &w.Colonies[id], nil
}

// AddBuildItem appends a facility to a colony's project queue.
type AddBuildItem struct {
	Colony ColonyID
	Type   FacilityType
}

func (c AddBuildItem) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Type >= NumFacilityTypes {
		return fmt.Errorf("unknown facility type %d", c.Type)
	}
	if !w.FacilityAvailable(c.Type) {
		return fmt.Errorf("%v needs a technology first", c.Type)
	}
	if err := w.SuitsSite(col, c.Type); err != nil {
		return err
	}
	col.Queue = append(col.Queue, BuildItem{Type: c.Type})
	return nil
}

// SuitsSite reports why a facility of type t would be useless or impossible
// at colony c, or nil.
func (w *World) SuitsSite(c *Colony, t FacilityType) error {
	switch {
	case c.Has(t):
		return fmt.Errorf("%s already has a %v", c.Name, t)
	case slices.ContainsFunc(c.Queue, func(it BuildItem) bool { return !it.orbital() && it.Type == t }):
		return fmt.Errorf("a %v is already queued at %s", t, c.Name)
	case Facilities[t].Planetary && c.Type != Surface:
		return fmt.Errorf("a %v works only on the surface of a world", t)
	case t == FieldGenerator && w.Bodies[c.Body].MagneticField:
		return fmt.Errorf("%s has its own magnetic field", w.Bodies[c.Body].Name)
	}
	return nil
}

// TearDown removes a facility from a colony at once. Nothing is refunded.
type TearDown struct {
	Colony ColonyID
	Type   FacilityType
}

func (c TearDown) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Type >= NumFacilityTypes || !col.Has(c.Type) {
		return fmt.Errorf("%s has no such facility", col.Name)
	}
	col.Facilities[c.Type] = false
	w.event(EventConstructionDone, col.ID, false, "%s: tore down the %v", col.Name, c.Type)
	return nil
}

// RemoveBuildItem removes an item from the project queue of a colony or, with
// Ship set, of a construction ship. The points spent on it are lost.
type RemoveBuildItem struct {
	Colony ColonyID
	Ship   ShipID // construction ship, or 0
	Index  int
}

func (c RemoveBuildItem) apply(w *World) error {
	q, err := w.queue(c.Colony, c.Ship)
	if err != nil {
		return err
	}
	if c.Index < 0 || c.Index >= len(*q) {
		return errors.New("queue index out of range")
	}
	*q = slices.Delete(*q, c.Index, c.Index+1)
	return nil
}

// MoveBuildItem moves an item of the project queue of a colony or, with Ship
// set, of a construction ship from index From to index To.
type MoveBuildItem struct {
	Colony   ColonyID
	Ship     ShipID // construction ship, or 0
	From, To int
}

func (c MoveBuildItem) apply(w *World) error {
	p, err := w.queue(c.Colony, c.Ship)
	if err != nil {
		return err
	}
	q := *p
	if c.From < 0 || c.From >= len(q) || c.To < 0 || c.To >= len(q) {
		return errors.New("queue index out of range")
	}
	it := q[c.From]
	*p = slices.Insert(slices.Delete(q, c.From, c.From+1), c.To, it)
	return nil
}

// AcceptProposal moves an automation proposal (Advised mode) to the end of
// the colony's project queue.
type AcceptProposal struct {
	Colony ColonyID
	Index  int
}

func (c AcceptProposal) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Index < 0 || c.Index >= len(col.Proposals) {
		return errors.New("proposal index out of range")
	}
	it := col.Proposals[c.Index]
	if err := w.SuitsSite(col, it.Type); err != nil {
		return err
	}
	col.Queue = append(col.Queue, it)
	col.Proposals = slices.Delete(col.Proposals, c.Index, c.Index+1)
	return nil
}

// SetConstructionMode sets a colony's construction automation mode.
type SetConstructionMode struct {
	Colony ColonyID
	Mode   AutoMode
}

func (c SetConstructionMode) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	col.Construction = c.Mode
	col.Proposals = nil
	return nil
}

// ShowBuild shows or collapses colony Colony's build buttons on F4.
type ShowBuild struct {
	Colony ColonyID
	Show   bool
}

func (c ShowBuild) apply(w *World) error {
	if c.Colony < 0 || int(c.Colony) >= len(w.Colonies) {
		return fmt.Errorf("no colony %d", c.Colony)
	}
	col := &w.Colonies[c.Colony]
	col.HideBuild = !c.Show
	if col.Silent != nil {
		col.Silent.Known.HideBuild = !c.Show
	}
	return nil
}

// ShowQueue shows or collapses colony Colony's project queue on F4.
type ShowQueue struct {
	Colony ColonyID
	Show   bool
}

func (c ShowQueue) apply(w *World) error {
	if c.Colony < 0 || int(c.Colony) >= len(w.Colonies) {
		return fmt.Errorf("no colony %d", c.Colony)
	}
	col := &w.Colonies[c.Colony]
	col.HideQueue = !c.Show
	if col.Silent != nil {
		col.Silent.Known.HideQueue = !c.Show
	}
	return nil
}

// SetFocus sets the research focus weight of one field.
type SetFocus struct {
	Field  Field
	Weight float64 // 0 to MaxFocus
}

func (c SetFocus) apply(w *World) error {
	if c.Field >= NumFields || c.Weight < 0 || c.Weight > MaxFocus {
		return fmt.Errorf("bad focus %v = %g", c.Field, c.Weight)
	}
	w.Research.Focus[c.Field] = c.Weight
	return nil
}

// SetResearchMode sets the research automation mode.
type SetResearchMode struct{ Mode AutoMode }

func (c SetResearchMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.Research.Auto.Mode = c.Mode
	return nil
}

// SetResearchPolicy sets the policy focus of one field.
type SetResearchPolicy struct {
	Field  Field
	Weight float64 // 0 to MaxFocus
}

func (c SetResearchPolicy) apply(w *World) error {
	if c.Field >= NumFields || c.Weight < 0 || c.Weight > MaxFocus {
		return fmt.Errorf("bad policy %v = %g", c.Field, c.Weight)
	}
	w.Research.Auto.Policy[c.Field] = c.Weight
	return nil
}

// AcceptResearchProposal sets the focus to the Advised-mode proposal.
type AcceptResearchProposal struct{}

func (AcceptResearchProposal) apply(w *World) error {
	w.Research.Focus = w.Research.Auto.Proposal
	return nil
}
