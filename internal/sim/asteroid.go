package sim

import (
	"fmt"
)

// Asteroid capture. See docs/design/ships.md#towing.

const (
	rockSlowdown  = 4     // a trip with a rock takes this many times as long
	cometWater    = 0.02  // share of an Earth-sized world a comet covers with water
	asteroidWater = 0.005 // the same for an asteroid
)

// CanCapture reports why ship s cannot capture an asteroid now, or nil.
func (w *World) CanCapture(s *Ship) error {
	switch {
	case !w.Research.Known[TechAsteroidCapture]:
		return fmt.Errorf("asteroid capture needs a technology first")
	case !s.Stats.Tow:
		return fmt.Errorf("%s has no tug module", s.Name)
	case s.Trip != nil || !w.Bodies[s.Body].Kind.IsBelt():
		return fmt.Errorf("%s is not at an asteroid or comet belt", s.Name)
	case w.Towed(s) != nil || w.Tug(s) != nil:
		return fmt.Errorf("%s is already in a tow", s.Name)
	case s.Asteroid != 0:
		return fmt.Errorf("%s already pushes an asteroid", s.Name)
	}
	return nil
}

// CaptureAsteroid has a ship with a tug module at a belt take hold of an
// asteroid or comet. The ship pushes it wherever it flies next in the system.
type CaptureAsteroid struct{ Ship ShipID }

func (c CaptureAsteroid) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if err := w.CanCapture(s); err != nil {
		return err
	}
	b := &w.Bodies[s.Body]
	s.Asteroid, s.Task = b.Kind, Task{Kind: TaskHaul}
	return nil
}

// ReleaseAsteroid lets go of a captured asteroid before it was moved; it
// stays in its belt.
type ReleaseAsteroid struct{ Ship ShipID }

func (c ReleaseAsteroid) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if s.Asteroid == 0 {
		return fmt.Errorf("%s pushes no asteroid", s.Name)
	}
	if s.Trip != nil {
		return fmt.Errorf("%s cannot let go in flight", s.Name)
	}
	s.Asteroid, s.Task = 0, Task{}
	return nil
}

// rockWater returns the share of world b that a rock from a belt of kind k
// covers with water.
func rockWater(k BodyKind, b *Body) float64 {
	water := asteroidWater
	if k == KindCometBelt {
		water = cometWater
	}
	return water / b.area()
}

// deliverAsteroid drops the asteroid or comet of ship s, which has just
// arrived, on the body it orbits. On a world with a solid surface it adds
// water; elsewhere it is no use.
func (w *World) deliverAsteroid(s *Ship) {
	if s.Asteroid == 0 {
		return
	}
	name := "an asteroid"
	if s.Asteroid == KindCometBelt {
		name = "a comet"
	}
	b := &w.Bodies[s.Body]
	effect := "which has no use for it"
	if b.Kind.IsSolid() {
		b.startTerraform()
		b.Water = min(1, b.Water+rockWater(s.Asteroid, b))
		effect = fmt.Sprintf("water and ice now cover %.0f%% of it", 100*b.Water)
	}
	s.Asteroid, s.Task = 0, Task{}
	w.event(EventShipArrived, -1, false, "%s brought %s to %s; %s", s.Name, name, b.Name, effect)
}

// towingAutomation runs daily: each idle tug brings comets or asteroids to a
// world of the player's in its system that
// has an atmospheric processor and too little water. The ship's own
// automation acts, so there is no light lag.
func (w *World) towingAutomation() {
	a := &w.TowingAuto
	a.Proposals = a.Proposals[:0]
	if a.Mode == Manual || !w.Research.Known[TechAsteroidCapture] {
		return
	}
	coming := map[BodyID]float64{} // water on its way, share of the surface
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Asteroid != 0 && s.Trip != nil {
			coming[s.Trip.Target] += rockWater(s.Asteroid, &w.Bodies[s.Trip.Target])
		}
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !w.idleTug(s) {
			continue
		}
		base := w.surveyBase(s, false)
		if w.refuel(s, base, a) {
			continue
		}
		belt, to, ok := w.nextRock(s, coming)
		switch {
		case !ok:
			w.restock(s, base, a)
		case s.Body != belt:
			w.send(s, belt, a, "to fetch water for "+w.Bodies[to].Name+" from")
		case a.Mode == Advised:
			a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: to, Rock: true})
			coming[to] += rockWater(w.Bodies[belt].Kind, &w.Bodies[to])
		default:
			if w.haul(s, to) == nil {
				coming[to] += rockWater(s.Asteroid, &w.Bodies[to])
			}
		}
	}
}

// idleTug reports whether s is a tug that automation may send for a rock.
func (w *World) idleTug(s *Ship) bool {
	return s.Stats.Tow && !s.Manual && s.Trip == nil && s.Task.Kind == TaskNone && s.Asteroid == 0 &&
		w.Towed(s) == nil && w.Tug(s) == nil && len(s.Queue) == 0 && s.Colonists == 0 && s.Troops == 0 &&
		(s.Crew > 0 || s.Stats.Automated)
}

// nextRock returns the belt where tug s should fetch a rock, and the world
// for it: the oldest colony that needs water and that s can serve, from the
// belt that gives the most water for the time. coming is the water already on
// its way to each world.
func (w *World) nextRock(s *Ship, coming map[BodyID]float64) (belt, to BodyID, ok bool) {
	system := w.SystemOf(s.Body)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		b := &w.Bodies[c.Body]
		if c.Owner != 0 || c.Blockaded || !c.Has(Processor) || b.System != system || b.Water+coming[b.ID] >= enoughWater {
			continue
		}
		best := 0.0
		for j := range w.Bodies {
			from := &w.Bodies[j]
			if !from.Kind.IsBelt() || from.System != system {
				continue
			}
			if t, ok := w.haulTime(s, from.ID, b.ID); ok && rockWater(from.Kind, b)/float64(t) > best {
				best, belt = rockWater(from.Kind, b)/float64(t), from.ID
			}
		}
		if best > 0 {
			return belt, b.ID, true
		}
	}
	return NoBody, NoBody, false
}

// haulTime returns how long s takes to fetch a rock from belt and bring it to
// body to, and whether it can do so before its crew runs out of supplies.
func (w *World) haulTime(s *Ship, belt, to BodyID) (Time, bool) {
	t := *s
	t.Crew = 0 // supplies are checked here, for both trips
	end := w.Time
	if s.Body != belt {
		out, dv, err := w.PlanTrip(&t, belt)
		if err != nil {
			return 0, false
		}
		t.Propellant -= w.tripBurn(&t, &out, dv)
		end = out.Arrive
	}
	t.Asteroid = w.Bodies[belt].Kind
	haul, err := w.tripFrom(&t, belt, end, to)
	if err != nil {
		return 0, false
	}
	d := haul.Arrive - w.Time
	return d, s.Crew == 0 || float64(d)/float64(Day)*supplyMargin <= s.Supplies/float64(s.Crew)
}

// haul has s, at a belt, capture a rock and leave with it for body to.
func (w *World) haul(s *Ship, to BodyID) error {
	if err := (CaptureAsteroid{Ship: s.ID}).apply(w); err != nil {
		return err
	}
	from := w.Bodies[s.Body].Name
	if err := (MoveShip{Ship: s.ID, Target: to}).apply(w); err != nil {
		s.Asteroid, s.Task = 0, Task{}
		return err
	}
	w.event(EventLogistics, -1, true, "%s brings a rock from %s to %s", s.Name, from, w.Bodies[to].Name)
	return nil
}

// SetTowingMode sets the comet towing automation mode.
type SetTowingMode struct{ Mode AutoMode }

func (c SetTowingMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.TowingAuto.Mode = c.Mode
	return nil
}

// AcceptTowingProposals sends the trips proposed in Advised mode.
type AcceptTowingProposals struct{}

func (AcceptTowingProposals) apply(w *World) error {
	for _, p := range w.TowingAuto.Proposals {
		s := w.Ship(p.Ship)
		switch {
		case s == nil || !w.idleTug(s):
		case p.Rock:
			_ = w.haul(s, p.Target)
		default:
			_ = MoveShip{Ship: p.Ship, Target: p.Target}.apply(w)
		}
	}
	w.TowingAuto.Proposals = nil
	return nil
}
