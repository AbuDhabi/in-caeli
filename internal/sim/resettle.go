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
	resettleStability = 50    // neither end may be less stable than this
	resettleKeep      = 2     // a source keeps at least this many times the load
	migrationShare    = 0.005 // of a source's people that move to colonies at the same body in a month
)

// isLiner reports whether s carries passengers and nothing else that
// automation manages.
func (s *Ship) isLiner() bool {
	return s.Stats.Passengers > 0 && s.Stats.Colonists == 0
}

// canTake reports whether destination c has room and life support for n
// more people of species id, whom it accepts, and is calm enough to take them. The newcomers work too, so
// they do not change the share of the need that is met.
func (w *World) canTake(c *Colony, n int64, id PolityID) bool {
	if c.Owner != 0 || c.Migration != MigrationDestination || c.Blockaded || w.UnderWay(c) || c.Stability < resettleStability || w.Accepts(c, id) != nil {
		return false
	}
	return w.roomFor(c, id)-float64(c.Population()) >= float64(n) && w.Met(c, JobLifeSupport) >= 1
}

// canSpare reports whether source c can give n people.
func (w *World) canSpare(c *Colony, n int64) bool {
	return c.Owner == 0 && c.Migration == MigrationSource && !c.Blockaded && !w.UnderWay(c) &&
		c.Population() >= resettleKeep*n
}

// migrate runs monthly: people move from sources to destinations at the same
// body, without ships.
func (w *World) migrate() {
	for i := range w.Colonies {
		src := &w.Colonies[i]
		left := int64(migrationShare * float64(src.Population()))
		if left == 0 || !w.canSpare(src, left) {
			continue
		}
		for dst := range w.ColoniesAt(src.Body) {
			coming := w.incoming(dst.ID)
			if left == 0 || !w.canTake(dst, coming+1, src.Species) {
				continue
			}
			n := src.takePeople(min(left, int64(w.roomFor(dst, src.Species))-dst.Population()-coming))
			w.settle(dst, n, src.Species)
			left -= n
		}
	}
}

// resettlement runs daily: idle liners deliver their passengers to a
// destination that can take them, and empty liners load at a source when
// some destination can take the load. An idle liner out of contact returns
// into contact. accepted runs the proposed trips: the player's orders, which
// do not reach liners out of contact.
func (w *World) resettlement(accepted bool) {
	a := &w.Resettlement
	a.Proposals = a.Proposals[:0]
	if a.Mode == Manual {
		return
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !s.isLiner() || s.Trip != nil || !s.Flown() {
			continue
		}
		if s.Task.Kind == TaskResettle {
			if (Settle{Ship: s.ID, Colony: s.Task.Colony}).apply(w) == nil {
				s.Task = Task{}
			} else if c := &w.Colonies[s.Task.Colony]; c.Body != s.Body || c.Owner != 0 || w.Accepts(c, s.Settlers) != nil {
				s.Task = Task{} // towed away, no longer ours or taken by another species: find another place tomorrow
			}
			continue
		}
		if s.Task.Kind != TaskNone || s.Manual || s.Silent != nil && (accepted || a.Mode == Advised) {
			continue
		}
		base := w.surveyBase(s, false)
		here, target, src := w.settlerTrip(s)
		if target == nil && src == nil {
			if s.Colonists == 0 && w.refuelling(s, base) || w.heliumForWork(s, base, a, func(full *Ship) bool {
				_, target, src := w.settlerTrip(full)
				return target != nil || src != nil
			}) {
				continue
			}
			// The crew would starve on the way back to a source: get propellant
			// for a faster trip.
			if s.Colonists == 0 && here == nil && w.settlersWait(s.Stats.PeopleCapacity()) &&
				s.Stats.Propellant-s.Propellant >= tonne && w.harvest(s, true) < 1 {
				if to, ok := w.fuelStop(s, base, false, false); ok {
					w.send(s, to, a, "to refuel at")
					continue
				}
			}
		}
		if src != nil && !w.keepsLink(s, src.Body) {
			if a.Mode == Advised {
				a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: src.Body})
			} else if (MoveShip{Ship: s.ID, Target: src.Body}).apply(w) == nil {
				w.shipEvent(s, EventLogistics, src.ID, true, "%s returns to %s for settlers", s.Name, src.Name)
			}
			continue
		}
		if target == nil {
			w.restock(s, base, a)
			continue
		}
		if w.keepsLink(s, target.Body) {
			continue
		}
		if a.Mode == Advised {
			a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: target.Body})
			continue
		}
		w.resettle(s, here, target)
	}
}

// settlerTrip returns what idle liner s can do next: take the people aboard, or
// those of source here, to target, or fly empty to source src. All are nil if
// there is nothing.
func (w *World) settlerTrip(s *Ship) (here, target, src *Colony) {
	load := s.Stats.PeopleCapacity()
	here = w.ownAt(s.Body, func(c *Colony) bool { return w.canSpare(c, load) && w.wantsSettlers(load, c.Species) })
	switch {
	case s.Colonists > 0:
		target = w.emptiestDestination(s, s.Colonists, s.Settlers)
	case here != nil:
		target = w.emptiestDestination(s, load, here.Species)
	default:
		src = w.nearestSource(s, load)
	}
	return here, target, src
}

// resettle loads liner s at colony from if it is empty and sends it to colony
// c.
func (w *World) resettle(s *Ship, from, c *Colony) {
	loaded := false
	if s.Colonists == 0 {
		if (LoadColonists{Ship: s.ID, Colony: from.ID}).apply(w) != nil {
			return
		}
		loaded = true
	}
	if err := (MoveShip{Ship: s.ID, Target: c.Body}).apply(w); err != nil {
		if loaded { // put them back
			_ = Settle{Ship: s.ID, Colony: from.ID}.apply(w)
		}
		return
	}
	s.Task = Task{Kind: TaskResettle, Colony: c.ID}
	w.shipEvent(s, EventLogistics, c.ID, true, "%s carries %s settlers to %s", s.Name, formatPeople(s.Colonists), c.Name)
}

// emptiestDestination returns the destination that n people of species id aboard s should
// go to: of those that can take them and that s can make a workTrip to, the one with the fewest people, those on their way there included
// (human). The nearest wins a tie. It returns nil if there is none.
func (w *World) emptiestDestination(s *Ship, n int64, id PolityID) *Colony {
	full := *s
	full.Colonists = n
	sx, sy := w.BodyPosition(s.Body, w.Time)
	var best *Colony
	var fewest int64
	bestD := math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		coming := w.incoming(c.ID)
		if c.Body == s.Body || !w.canTake(c, n+coming, id) {
			continue
		}
		d := w.SystemDistance(w.SystemOf(s.Body), w.SystemOf(c.Body)) * LightYear
		if d == 0 {
			x, y := w.BodyPosition(c.Body, w.Time)
			d = math.Hypot(x-sx, y-sy)
		}
		people := c.Population() + coming
		if best != nil && (people > fewest || people == fewest && d >= bestD) {
			continue
		}
		if _, ok := w.workTrip(&full, c); ok {
			best, fewest, bestD = c, people, d
		}
	}
	return best
}

// settlersWait reports whether some source has n people whom a destination can
// take.
func (w *World) settlersWait(n int64) bool {
	for i := range w.Colonies {
		if c := &w.Colonies[i]; w.canSpare(c, n) && w.wantsSettlers(n, c.Species) {
			return true
		}
	}
	return false
}

// wantsSettlers reports whether some destination can take n more people of
// species id.
func (w *World) wantsSettlers(n int64, id PolityID) bool {
	for i := range w.Colonies {
		if c := &w.Colonies[i]; w.canTake(c, n+w.incoming(c.ID), id) {
			return true
		}
	}
	return false
}

// reachesFed reports whether s can fly to body target with supplies for
// everyone aboard all the way. PlanTrip lets a crew go hungry on the way to a
// colony of ours.
func (w *World) reachesFed(s *Ship, target BodyID) bool {
	tr, _, err := w.PlanTrip(s, target)
	return err == nil && w.fed(s, &tr)
}

// fed reports whether the supplies of s last everyone aboard for trip tr.
func (w *World) fed(s *Ship, tr *Trip) bool { return s.Eaters() == 0 || tr.days() <= s.SupplyDays() }

// days returns how long trip tr takes.
func (tr *Trip) days() float64 { return float64(tr.Arrive-tr.Depart) / float64(Day) }

// workTrip plans the trip of liner or freighter s to colony c, and reports
// whether automation may send it: with supplies for everyone aboard all the way
// and helium-3 to get away again.
func (w *World) workTrip(s *Ship, c *Colony) (Trip, bool) {
	tr, _, err := w.PlanTrip(s, c.Body)
	return tr, err == nil && w.fed(s, &tr) && w.returns(s, &tr, c)
}

// nearestSource returns the source nearest to s that can spare n people whom a
// destination can take, and that s can make a workTrip to, or nil.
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
		if d >= bestD || !w.wantsSettlers(n, c.Species) {
			continue
		}
		if _, ok := w.workTrip(s, c); ok {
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

// AcceptResettlement carries out the trips proposed in Advised mode, planned
// anew for now.
type AcceptResettlement struct{}

func (AcceptResettlement) apply(w *World) error {
	mode := w.Resettlement.Mode
	w.Resettlement.Mode = Automatic
	w.resettlement(true)
	w.Resettlement.Mode = mode
	return nil
}
