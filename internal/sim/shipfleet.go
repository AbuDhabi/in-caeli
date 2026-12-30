package sim

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// The player's fleets: ships with the same Ship.Fleet. Fleet, the type, is an
// alien fleet. See docs/design/ships.md#fleets.

// FleetShips returns the ships of the player's fleet n.
func (w *World) FleetShips(n int) []ShipID {
	var ids []ShipID
	for i := range w.Ships {
		if w.Ships[i].Fleet == n {
			ids = append(ids, w.Ships[i].ID)
		}
	}
	return ids
}

// FreeFleet returns the lowest number that no fleet of the player's has.
func (w *World) FreeFleet() int {
	n := 1
	for len(w.FleetShips(n)) > 0 {
		n++
	}
	return n
}

// SetFleet puts ships into fleet Fleet, or with 0 into none. Each leaves the
// fleet it was in. It is only a note on our side, so it needs no contact.
type SetFleet struct {
	Ships []ShipID
	Fleet int
}

func (c SetFleet) apply(w *World) error {
	if c.Fleet < 0 {
		return fmt.Errorf("no fleet %d", c.Fleet)
	}
	for _, id := range c.Ships {
		if w.Ship(id) == nil {
			return fmt.Errorf("no ship %d", id)
		}
	}
	for _, id := range c.Ships {
		w.Ship(id).Fleet = c.Fleet
	}
	return nil
}

// FleetOrder gives ships of fleet Fleet an order each. If one is refused, all
// are (human). If the whole fleet is at the same place, it travels together.
type FleetOrder struct {
	Fleet  int
	Orders []Command
}

func (c FleetOrder) apply(w *World) error {
	var orders []Command
	for _, o := range c.Orders {
		if to, ok := o.(SendToSystem); ok {
			if err := w.EnsureSystem(to.System); err != nil {
				return err
			}
			o = MoveShip{Ship: to.Ship, Target: w.Systems[to.System].FirstBody}
		}
		if r, ok := o.(RefuelShip); ok && w.Ship(r.Ship) != nil {
			to, err := w.refuelStop(w.Ship(r.Ship), r.Giant)
			if err != nil {
				return err
			}
			o = MoveShip{Ship: r.Ship, Target: to}
		}
		id := ShipID(0)
		switch o := o.(type) {
		case MoveShip:
			id = o.Ship
		case CancelOrder:
			id = o.Ship
		}
		if s := w.Ship(id); s != nil {
			if t := w.Tug(s); t != nil && t.Fleet == c.Fleet {
				continue // its tug brings it along
			}
		}
		orders = append(orders, o)
	}
	if p := w.fleetPace(c.Fleet); p != nil {
		for i, o := range orders {
			switch o := o.(type) {
			case MoveShip:
				o.pace = p
				orders[i] = o
			case CancelOrder:
				o.pace = p
				orders[i] = o
			}
		}
	}
	// Try them on a copy of all that orders to ships change. Trips are
	// replaced, never changed.
	trial := *w
	trial.Polities = slices.Clone(w.Polities) // settling on their world shows them that we exist
	trial.Ships, trial.Colonies, trial.Events = slices.Clone(w.Ships), slices.Clone(w.Colonies), slices.Clip(w.Events)
	for i := range trial.Colonies {
		col := &trial.Colonies[i]
		col.Pops, col.Queue = slices.Clone(col.Pops), slices.Clone(col.Queue)
	}
	for _, o := range orders {
		if err := trial.Apply(o); err != nil {
			return err
		}
	}
	var errs []error
	for _, o := range orders {
		errs = append(errs, w.Apply(o))
	}
	return errors.Join(errs...)
}

// pace holds what the slowest ships of a fleet can do.
type pace struct {
	accel, deltaV float64 // m/s², m/s
	warp          float64 // ly per day
}

// fleetPace returns the pace at which fleet n travels together, or nil if its
// ships are not all at the same place. Ships that cannot fly at all do not
// count: their own order says why.
func (w *World) fleetPace(n int) *pace {
	p := pace{math.Inf(1), math.Inf(1), math.Inf(1)}
	ids := w.FleetShips(n)
	for _, id := range ids {
		s := w.Ship(id)
		if w.ShipPlace(s, w.Time) != w.ShipPlace(w.Ship(ids[0]), w.Time) {
			return nil
		}
		if w.Tug(s) != nil || s.Propellant <= 0 {
			continue
		}
		a, dv := w.drive(w.parked(s))
		p.accel, p.deltaV = min(p.accel, a), min(p.deltaV, dv)
		if s.Stats.WarpSpeed > 0 {
			p.warp = min(p.warp, s.Stats.WarpSpeed)
		}
	}
	return &p
}
