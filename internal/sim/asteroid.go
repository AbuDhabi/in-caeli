package sim

import "fmt"

// Asteroid capture. See docs/design/ships.md#asteroid-capture.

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

// deliverAsteroid drops the asteroid or comet of ship s, which has just
// arrived, on the body it orbits. On a world that can be terraformed it
// adds water; elsewhere it is no use.
func (w *World) deliverAsteroid(s *Ship) {
	if s.Asteroid == 0 {
		return
	}
	water, name := asteroidWater, "an asteroid"
	if s.Asteroid == KindCometBelt {
		water, name = cometWater, "a comet"
	}
	s.Asteroid, s.Task = 0, Task{}
	b := &w.Bodies[s.Body]
	effect := "which has no use for it"
	if Terraformable(b) {
		b.startTerraform()
		r := b.Radius / EarthRadius
		b.Water = min(1, b.Water+water/(r*r))
		effect = fmt.Sprintf("water and ice now cover %.0f%% of it", 100*b.Water)
	}
	w.event(EventShipArrived, -1, false, "%s brought %s to %s; %s", s.Name, name, b.Name, effect)
}
