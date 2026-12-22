package sim

import (
	"fmt"
	"slices"
)

// Asteroid capture. See docs/design/ships.md#asteroid-capture.

const (
	asteroidMass  = 100e6 // t of a captured asteroid or comet
	rockDelivered = 0.75  // share of it left after a trip; the rest is thrown out to move it
	rockSlowdown  = 4     // a trip with a rock takes this many times as long
)

// excavate takes t tonnes from b's deposits, in proportion to what each
// holds. ok is false, and nothing is taken, if there is not enough.
func (b *Body) excavate(t float64) (rock Stockpile, ok bool) {
	total := 0.0
	for _, d := range b.Deposits {
		total += d.Amount
	}
	if total < t {
		return rock, false
	}
	for i := range b.Deposits {
		d := &b.Deposits[i]
		part := d.Amount * t / total
		d.Amount -= part
		rock[d.Resource] += part
	}
	return rock, true
}

// CanCapture reports why ship s cannot capture an asteroid now, or nil.
func (w *World) CanCapture(s *Ship) error {
	switch {
	case !w.Research.Known[TechAsteroidCapture]:
		return fmt.Errorf("asteroid capture needs a technology first")
	case !s.Stats.Tow:
		return fmt.Errorf("%s has no tow rig", s.Name)
	case s.Trip != nil || !w.Bodies[s.Body].Kind.IsBelt():
		return fmt.Errorf("%s is not at an asteroid or comet belt", s.Name)
	case w.Towed(s) != nil || w.Tug(s) != nil:
		return fmt.Errorf("%s is already in a tow", s.Name)
	case s.Asteroid.Total() > 0:
		return fmt.Errorf("%s already pushes an asteroid", s.Name)
	}
	return nil
}

// CaptureAsteroid has a ship with a tow rig at a belt take hold of an
// asteroid or comet, made of what the belt is made of. The ship pushes it
// wherever it flies next in the system.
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
	rock, ok := b.excavate(asteroidMass)
	if !ok {
		return fmt.Errorf("%s has no asteroid left that is large enough", b.Name)
	}
	s.Asteroid, s.Task = rock, Task{Kind: TaskHaul}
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
	if s.Asteroid.Total() == 0 {
		return fmt.Errorf("%s pushes no asteroid", s.Name)
	}
	if s.Trip != nil {
		return fmt.Errorf("%s cannot let go in flight", s.Name)
	}
	w.dropRock(s, 1)
	return nil
}

// deliverAsteroid adds the asteroid of ship s, which has just arrived, to
// the deposits of the body it orbits.
func (w *World) deliverAsteroid(s *Ship) {
	if s.Asteroid.Total() == 0 {
		return
	}
	w.dropRock(s, rockDelivered)
	w.event(EventShipArrived, -1, false, "%s brought an asteroid of %.0f million t to %s", s.Name,
		asteroidMass*rockDelivered/1e6, w.Bodies[s.Body].Name)
}

// dropRock adds share of the asteroid of s to the deposits of the body it
// orbits, as deposits of access 1 that mines use up first.
func (w *World) dropRock(s *Ship, share float64) {
	b := &w.Bodies[s.Body]
	for r, t := range s.Asteroid {
		if t == 0 {
			continue
		}
		i := slices.IndexFunc(b.Deposits, func(d Deposit) bool { return d.Resource == Resource(r) && d.Access == 1 })
		if i < 0 {
			b.Deposits = slices.Insert(b.Deposits, 0, Deposit{Resource: Resource(r), Access: 1})
			i = 0
		}
		b.Deposits[i].Amount += t * share
	}
	s.Asteroid = Stockpile{}
	if s.Task.Kind == TaskHaul {
		s.Task = Task{}
	}
}
