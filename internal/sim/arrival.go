package sim

import (
	"fmt"
	"math"
)

// Orders for the arrival of a ship, refuelling and calling orders off. See
// docs/design/ships.md#orders-for-the-arrival.

// OnArrival tells a ship under way what to do in the hour it arrives. With a
// Task of kind TaskNone it just goes there. A new course calls it off.
type OnArrival struct {
	Ship ShipID
	Task Task
}

func (c OnArrival) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if s.Trip == nil || s.Trip.Drift {
		return fmt.Errorf("%s is not on its way anywhere", s.Name)
	}
	if s.Asteroid != 0 {
		return fmt.Errorf("%s has a rock to bring there", s.Name)
	}
	if _, err := w.ArrivalWork(s, c.Task); err != nil {
		return err
	}
	s.Task = c.Task
	return nil
}

// ArrivalWork reports why ship s cannot do task t where it is flying to, or
// nil, and whether it has anything to do then: a liner without passengers can
// settle people, but has none.
func (w *World) ArrivalWork(s *Ship, t Task) (work bool, err error) {
	at := *s // as it will be there
	at.Body, at.Trip, at.Task = s.TripTarget(), nil, Task{}
	switch t.Kind {
	case TaskNone:
		return true, nil
	case TaskColonize:
		return true, w.CanColonize(&at, at.Body)
	case TaskDeploy:
		return true, w.CanDeploy(&at, at.Body)
	case TaskCapture:
		return true, w.CanCapture(&at)
	case TaskCopy:
		return true, w.CanClone(&at)
	case TaskBombard:
		if w.enemyAt(at.Body) == nil {
			return false, fmt.Errorf("no enemy colony is at %s", w.Bodies[at.Body].Name)
		}
		return !s.Bombard, w.CanBombard(&at)
	}
	c, err := w.docked(&at, t.Colony)
	if err != nil {
		return false, err
	}
	switch t.Kind {
	case TaskSettle, TaskBoard:
		if s.Stats.PeopleCapacity() == 0 {
			return false, fmt.Errorf("%s carries no passengers or colonists", s.Name)
		}
		if t.Kind == TaskSettle {
			return s.Colonists > 0, w.Accepts(c, s.Settlers)
		}
		return s.Colonists < s.Stats.PeopleCapacity() && (s.Colonists == 0 || s.Settlers == c.Species), nil
	case TaskUnload, TaskLoadGoods:
		if s.Stats.Cargo == 0 {
			return false, fmt.Errorf("%s has no cargo hold", s.Name)
		}
		if t.Kind == TaskUnload {
			return s.Cargo > 0, nil
		}
		return s.Cargo == 0 || s.Cargo < s.Stats.Cargo && s.CargoFrom == at.Body, nil
	case TaskLand:
		switch {
		case s.Stats.Troops+s.Soldiers() == 0:
			return false, fmt.Errorf("%s carries no soldiers", s.Name)
		case s.Army+s.RobotArmy > 0 && !c.Type.TakesArmies():
			return false, fmt.Errorf("%s has no room for an army", c.Name)
		}
		return s.Soldiers() > 0, nil
	case TaskLoadTroops:
		if t.Unit >= numUnits || s.Stats.Troops < t.Unit.Size() {
			return false, fmt.Errorf("%s has too few troop bays", s.Name)
		}
		return s.Stats.Troops-s.Soldiers() >= t.Unit.Size(), nil
	case TaskTow:
		return true, w.CanTowHabitat(&at, c)
	case TaskScrap:
		if !c.Has(Shipyard) {
			return false, fmt.Errorf("%s has no shipyard", c.Name)
		}
		return true, nil
	}
	return false, fmt.Errorf("unknown order %d", t.Kind)
}

// ArrivalTasks returns what ship s, under way, has to choose from for its
// arrival, first just going there. A ship with a rock in tow has no choice.
func (w *World) ArrivalTasks(s *Ship) []Task {
	if s.Trip == nil || s.Trip.Drift || s.Asteroid != 0 {
		return nil
	}
	var ts []Task
	add := func(t Task) {
		if work, err := w.ArrivalWork(s, t); work && err == nil {
			ts = append(ts, t)
		}
	}
	for _, k := range []TaskKind{TaskNone, TaskColonize, TaskDeploy, TaskCapture, TaskCopy, TaskBombard} {
		add(Task{Kind: k})
	}
	for _, c := range w.OwnColonies(s.Trip.Target) {
		for _, k := range []TaskKind{TaskSettle, TaskBoard, TaskUnload, TaskLoadGoods, TaskLand} {
			add(Task{Kind: k, Colony: c.ID})
		}
		known, _ := w.KnownColony(c)
		for u := range numUnits {
			if *known.force(u).n > 0 {
				add(Task{Kind: TaskLoadTroops, Colony: c.ID, Unit: u})
			}
		}
		add(Task{Kind: TaskTow, Colony: c.ID})
		add(Task{Kind: TaskScrap, Colony: c.ID})
	}
	return ts
}

// deed returns the command that the task of s comes to once it has arrived, or
// nil if it has no such task. Scrapping is up to scrapArrived.
func (s *Ship) deed() Command {
	id, c := s.ID, s.Task.Colony
	switch s.Task.Kind {
	case TaskColonize:
		return FoundColony{Ship: id}
	case TaskDeploy:
		return DeployTerraformer{Ship: id}
	case TaskCapture:
		return CaptureAsteroid{Ship: id}
	case TaskCopy:
		return CloneShip{Ship: id}
	case TaskBombard:
		return SetBombard{Ship: id, On: true}
	case TaskSettle:
		return Settle{Ship: id, Colony: c}
	case TaskBoard:
		return LoadColonists{Ship: id, Colony: c}
	case TaskUnload:
		return UnloadGoods{Ship: id, Colony: c}
	case TaskLoadGoods:
		return LoadGoods{Ship: id, Colony: c}
	case TaskLand:
		return LandTroops{Ship: id, Colony: c}
	case TaskLoadTroops:
		return LoadTroops{Ship: id, Colony: c, Unit: s.Task.Unit}
	case TaskTow:
		return TowHabitat{Tug: id, Colony: c}
	}
	return nil
}

// doArrived has ships that have arrived do what they were sent for, also out
// of contact. If a colony of ours was founded on a world before the ship that
// was to do so came, the people join it as far as it has room. It runs every
// tick after moveShips.
func (w *World) doArrived() {
	var ids []ShipID
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Trip == nil && s.deed() != nil {
			ids = append(ids, s.ID)
		}
	}
	for _, id := range ids {
		s := w.Ship(id)
		do, kind := s.deed(), s.Task.Kind
		s.Task = Task{}
		err := do.apply(w)
		if err == nil {
			continue
		}
		if kind == TaskColonize {
			if c := w.surfaceOf(s.Body, s.Founders()); c != nil && (Settle{Ship: id, Colony: c.ID}).apply(w) == nil {
				continue
			}
			w.shipEvent(s, EventOrderFailed, -1, false, "%s founded no colony: %v", s.Name, err)
			continue
		}
		w.shipEvent(s, EventOrderFailed, -1, false, "%s could not carry out its order at %s: %v", s.Name, w.Bodies[s.Body].Name, err)
	}
}

// Start is where a ship set out on a trip, and what it had aboard then.
type Start struct {
	Body       BodyID  // the last body it orbited
	Propellant float64 // kg; 0 if it got the order for this trip under way
	WarpFuel   float64 // t of helium-3
}

// parked returns s as it was before it got the order for its trip, if that was
// within this hour: it has not left yet. Else it returns s itself.
func (w *World) parked(s *Ship) *Ship {
	if s.Trip == nil || s.Trip.Depart != w.Time || s.Trip.Start == nil || s.Trip.Start.Propellant == 0 {
		return s
	}
	p, from := *s, s.Trip.Start
	p.Body, p.Trip, p.Propellant, p.WarpFuel = from.Body, nil, from.Propellant, from.WarpFuel
	return &p
}

// CancelOrder calls off the trip of a ship and what it was to do there. In the
// hour of the order nothing has happened yet; later the ship turns back to the
// body it came from, on its own propellant.
type CancelOrder struct {
	Ship ShipID

	pace *pace // of its fleet, or nil
}

func (c CancelOrder) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if s.Trip == nil || s.Trip.Drift {
		return fmt.Errorf("%s has no order to cancel", s.Name)
	}
	if t := w.Tug(s); t != nil {
		return fmt.Errorf("%s is in tow by %s", s.Name, t.Name)
	}
	if p := w.parked(s); p != s {
		s.Body, s.Trip, s.Propellant, s.WarpFuel = p.Body, nil, p.Propellant, p.WarpFuel
		if t := w.Towed(s); t != nil {
			t.Body, t.Trip = s.Body, nil
		} else if h := w.TowedHabitat(s); h != nil {
			if h.Body = s.Body; !w.Adrift(h) {
				h.Share = h.WorldShare
			}
		}
	} else {
		from := s.Trip.Start
		if from == nil { // a save from before trips had one
			return fmt.Errorf("nobody noted where %s came from; send it somewhere else", s.Name)
		}
		if s.Trip.Target != from.Body {
			if err := (MoveShip{Ship: s.ID, Target: from.Body, pace: c.pace}).apply(w); err != nil {
				return err
			}
		} else if s.Task.Kind == TaskNone {
			return fmt.Errorf("%s is on its way back to %s already", s.Name, w.Bodies[from.Body].Name)
		}
	}
	if s.Asteroid == 0 {
		s.Task = Task{}
	}
	return nil
}

// RefuelShip sends a ship where it can fill its tanks soonest: to a colony of
// ours with a fuel refinery or, with Giant, to a gas or ice giant for its fuel
// scoops.
type RefuelShip struct {
	Ship  ShipID
	Giant bool
}

func (c RefuelShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	to, err := w.refuelStop(s, c.Giant)
	if err != nil {
		return err
	}
	return MoveShip{Ship: c.Ship, Target: to}.apply(w)
}

// refuelStop returns the body that RefuelShip sends s to.
func (w *World) refuelStop(s *Ship, giant bool) (BodyID, error) {
	if giant && s.Stats.Scoop == 0 {
		return NoBody, fmt.Errorf("%s has no fuel scoops", s.Name)
	}
	s = w.parked(s)
	best, arrive := NoBody, Time(math.MaxInt64)
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if giant && (!b.Kind.IsGiant() || w.SurveyOf(b.ID).Level < Observed) || !giant && w.ownAt(b.ID, (*Colony).refuels) == nil {
			continue
		}
		if s.Trip == nil && s.Body == b.ID {
			return NoBody, fmt.Errorf("%s can refuel at %s, where it is", s.Name, b.Name)
		}
		if tr, _, err := w.PlanTrip(s, b.ID); err == nil && tr.Arrive < arrive {
			best, arrive = b.ID, tr.Arrive
		}
	}
	if best == NoBody {
		what := "fuel refinery of ours"
		if giant {
			what = "gas or ice giant"
		}
		return NoBody, fmt.Errorf("%s cannot reach a %s", s.Name, what)
	}
	return best, nil
}
