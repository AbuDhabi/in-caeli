package sim

import (
	"fmt"
	"math"
)

// MigrationRole marks a colony for automated resettlement.
type MigrationRole uint8

const (
	NoMigration MigrationRole = iota
	MigrationSource
	MigrationDestination

	numMigrationRoles
)

var migrationNames = [numMigrationRoles]string{"none", "source", "destination"}

func (r MigrationRole) String() string { return migrationNames[r] }

// NextMigrationRole cycles none, source, destination.
func NextMigrationRole(r MigrationRole) MigrationRole { return (r + 1) % numMigrationRoles }

// SetMigrationRole marks a player colony as a source or destination of
// resettlement, or neither.
type SetMigrationRole struct {
	Colony ColonyID
	Role   MigrationRole
}

func (c SetMigrationRole) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Role >= numMigrationRoles {
		return fmt.Errorf("unknown migration role %d", c.Role)
	}
	col.Migration = c.Role
	return nil
}

// Resettlement rules. A source or destination is only a permission:
// people move only when the destination can take them.
const (
	resettleStability = 50 // neither end may be less stable than this
	resettleKeep      = 2  // a source keeps at least this many times the load
)

// isLiner reports whether s carries passengers and nothing else that
// automation manages.
func (s *Ship) isLiner() bool {
	return s.Stats.Passengers > 0 && s.Stats.Colonists == 0 && s.Stats.Cargo == 0
}

// canTake reports whether destination c has housing and food for n more
// people and is calm enough to take them.
func (w *World) canTake(c *Colony, n int64) bool {
	if c.Owner != 0 || c.Migration != MigrationDestination || c.Blockaded || c.Stability < resettleStability {
		return false
	}
	pop := float64(c.Population())
	if c.capacity(w)-pop < float64(n) {
		return false
	}
	spare := c.Produced[Food] - pop*FoodPerPerson
	return !c.Short[Food] && spare >= float64(n)*FoodPerPerson
}

// canSpare reports whether source c can give n people.
func (w *World) canSpare(c *Colony, n int64) bool {
	return c.Owner == 0 && c.Migration == MigrationSource && !c.Blockaded &&
		c.Population() >= resettleKeep*n
}

// resettlement runs daily: idle liners deliver their passengers to a
// destination that can take them, and empty liners load at a source when
// some destination can take the load.
func (w *World) resettlement() {
	a := &w.Resettlement
	a.Proposals = a.Proposals[:0]
	if a.Mode == Manual {
		return
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !s.isLiner() || s.Trip != nil || (s.Crew == 0 && !s.Stats.Automated) {
			continue
		}
		here := w.ColonyAt(s.Body)
		if s.Task.Kind == TaskResettle {
			if here != nil && here.ID == s.Task.Colony {
				if err := (Settle{Ship: s.ID}).apply(w); err == nil {
					s.Task = Task{}
				}
			}
			continue
		}
		if s.Task.Kind != TaskNone || s.Manual {
			continue
		}
		load := s.Stats.PeopleCapacity()
		var target *Colony
		switch {
		case s.Colonists > 0:
			target = w.nearestDestination(s, s.Colonists)
		case here != nil && w.canSpare(here, load):
			target = w.nearestDestination(s, load)
		case w.wantsSettlers(load):
			// Empty and away from a source: fly to the nearest source.
			if src := w.nearestSource(s, load); src != nil {
				if a.Mode == Advised {
					a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: src.Body})
				} else if (MoveShip{Ship: s.ID, Target: src.Body}).apply(w) == nil {
					w.event(EventLogistics, src.ID, true, "%s returns to %s for settlers", s.Name, src.Name)
				}
			}
			continue
		}
		if target == nil {
			continue
		}
		if a.Mode == Advised {
			a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: target.Body})
			continue
		}
		w.resettle(s, target)
	}
}

// resettle loads liner s if it is empty and sends it to colony c.
func (w *World) resettle(s *Ship, c *Colony) {
	loaded := false
	if s.Colonists == 0 {
		if (LoadColonists{Ship: s.ID}).apply(w) != nil {
			return
		}
		loaded = true
	}
	if err := (MoveShip{Ship: s.ID, Target: c.Body}).apply(w); err != nil {
		if loaded { // put them back
			_ = Settle{Ship: s.ID}.apply(w)
		}
		return
	}
	s.Task = Task{Kind: TaskResettle, Colony: c.ID}
	w.event(EventLogistics, c.ID, true, "%s carries %s settlers to %s", s.Name, formatPeople(s.Colonists), c.Name)
}

// nearestDestination returns the destination nearest to s that can take n
// people and that no other liner is already bringing people to, or nil.
func (w *World) nearestDestination(s *Ship, n int64) *Colony {
	sx, sy := w.BodyPosition(s.Body, w.Time)
	var best *Colony
	bestD := math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Body == s.Body || !w.canTake(c, n+w.incoming(c.ID)) {
			continue
		}
		d := w.SystemDistance(w.SystemOf(s.Body), w.SystemOf(c.Body)) * LightYear
		if d == 0 {
			x, y := w.BodyPosition(c.Body, w.Time)
			d = math.Hypot(x-sx, y-sy)
		}
		if d < bestD {
			best, bestD = c, d
		}
	}
	return best
}

// wantsSettlers reports whether some destination can take n more people.
func (w *World) wantsSettlers(n int64) bool {
	for i := range w.Colonies {
		if c := &w.Colonies[i]; w.canTake(c, n+w.incoming(c.ID)) {
			return true
		}
	}
	return false
}

// nearestSource returns the source nearest to s that can spare n people, or
// nil.
func (w *World) nearestSource(s *Ship, n int64) *Colony {
	sx, sy := w.BodyPosition(s.Body, w.Time)
	var best *Colony
	bestD := math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Body == s.Body || !w.canSpare(c, n) {
			continue
		}
		d := w.SystemDistance(w.SystemOf(s.Body), w.SystemOf(c.Body)) * LightYear
		if d == 0 {
			x, y := w.BodyPosition(c.Body, w.Time)
			d = math.Hypot(x-sx, y-sy)
		}
		if d < bestD {
			best, bestD = c, d
		}
	}
	return best
}

// incoming returns the people liners are carrying to colony id.
func (w *World) incoming(id ColonyID) int64 {
	n := int64(0)
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Task.Kind == TaskResettle && s.Task.Colony == id {
			n += s.Colonists
		}
	}
	return n
}

// SetResettlementMode sets the resettlement automation mode.
type SetResettlementMode struct{ Mode AutoMode }

func (c SetResettlementMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.Resettlement.Mode = c.Mode
	return nil
}

// AcceptResettlement carries out the trips proposed in Advised mode.
type AcceptResettlement struct{}

func (AcceptResettlement) apply(w *World) error {
	for _, p := range w.Resettlement.Proposals {
		s, c := w.Ship(p.Ship), w.ColonyAt(p.Target)
		if s != nil && c != nil && !s.Manual && s.Trip == nil && s.Task.Kind == TaskNone {
			w.resettle(s, c)
		}
	}
	w.Resettlement.Proposals = nil
	return nil
}
