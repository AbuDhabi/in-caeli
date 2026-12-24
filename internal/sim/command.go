package sim

import (
	"errors"
	"fmt"
	"slices"
)

// Command is a player action. The client never changes World directly; it
// passes commands to World.Apply, which validates and applies them at once,
// also while paused, except orders delayed by light lag (see lag.go).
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

// AddBuildItem appends a facility to a colony's construction queue.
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

// cylinderLight is the least starlight (Earth's is 1) that runs an O'Neill
// cylinder: out to about 3 AU from the Sun.
const cylinderLight = 0.1

// SuitsSite reports why a facility of type t would be useless or impossible
// at colony c, or nil.
func (w *World) SuitsSite(c *Colony, t FacilityType) error {
	switch f := &Facilities[t]; {
	case f.Housing > 0 && c.Type == Surface:
		return fmt.Errorf("%s needs no %v: people live on the surface", c.Name, t)
	case f.InBelt && !w.Bodies[c.Body].Kind.IsBelt():
		return fmt.Errorf("a %v needs an asteroid or comet belt", t)
	case f.Single && (c.Count(t) > 0 || slices.ContainsFunc(c.Queue, func(it BuildItem) bool { return it.Type == t })):
		return fmt.Errorf("%s needs only one %v", c.Name, t)
	case t == ONeillCylinder && w.Starlight(c.Body) < cylinderLight:
		return fmt.Errorf("%s has too little sunlight for an %v", c.Name, t)
	}
	return nil
}

// RemoveBuildItem removes an item from a colony's construction queue.
// The points spent on it are lost.
type RemoveBuildItem struct {
	Colony ColonyID
	Index  int
}

func (c RemoveBuildItem) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Index < 0 || c.Index >= len(col.Queue) {
		return errors.New("queue index out of range")
	}
	col.Queue = slices.Delete(col.Queue, c.Index, c.Index+1)
	return nil
}

// MoveBuildItem moves a queue item from index From to index To.
type MoveBuildItem struct {
	Colony   ColonyID
	From, To int
}

func (c MoveBuildItem) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	q := col.Queue
	if c.From < 0 || c.From >= len(q) || c.To < 0 || c.To >= len(q) {
		return errors.New("queue index out of range")
	}
	it := q[c.From]
	col.Queue = slices.Insert(slices.Delete(q, c.From, c.From+1), c.To, it)
	return nil
}

// AcceptProposal moves an automation proposal (Advised mode) to the end of
// the colony's construction queue.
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
	col.Queue = append(col.Queue, col.Proposals[c.Index])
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
	w.Colonies[c.Colony].HideBuild = !c.Show
	return nil
}

// ShowQueue shows or collapses colony Colony's construction queue on F4.
type ShowQueue struct {
	Colony ColonyID
	Show   bool
}

func (c ShowQueue) apply(w *World) error {
	if c.Colony < 0 || int(c.Colony) >= len(w.Colonies) {
		return fmt.Errorf("no colony %d", c.Colony)
	}
	w.Colonies[c.Colony].HideQueue = !c.Show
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
