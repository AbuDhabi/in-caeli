package sim

import (
	"fmt"
	"math"
)

// Losses of crew and automation, and ships that nothing can fly any more. See
// docs/design/ships.md#losing-crew-or-automation.

// Flown reports whether s has what it takes to fly: some of its crew or of its
// automation modules.
func (s *Ship) Flown() bool {
	left, _ := s.Automation()
	return s.crew() > 0 || left > 0
}

// crew returns the people who run s: its crew and, on a ship without troop bays,
// its marines. They captured it and are its crew for the time being (human).
func (s *Ship) crew() float64 { return float64(s.Crew) + s.PrizeCrew() }

// PrizeCrew returns the marines who are the temporary crew of a ship they
// captured, robots included.
func (s *Ship) PrizeCrew() float64 {
	if s.Stats.Troops > 0 {
		return 0
	}
	return s.Marines + s.RobotMarines
}

// Automation returns how many automation modules of s work, and how many it
// needs to do without a crew; 0 for a ship that has too few by design.
func (s *Ship) Automation() (left, need int) {
	if !s.Stats.Automated {
		return 0, 0
	}
	need = int(math.Ceil(s.Stats.DryMass/ShipComponents[CompAutomation].Automates - 1e-9))
	// Ships from older saves do not know how many they were built with.
	return max(s.Stats.Automation, need) - s.AutomationLost, need
}

// Staff returns the share of the crew or automation it needs that s still has,
// 0 to 1. Everything but flying goes at that share (human).
func (s *Ship) Staff() float64 {
	if left, need := s.Automation(); need > 0 {
		return min(1, float64(left)/float64(need))
	}
	if s.Stats.Crew == 0 {
		return 1
	}
	return min(1, s.crew()/float64(s.Stats.Crew))
}

// ShipOutput returns the share of full strength at which the modules of s work:
// that of its power and of its crew or automation.
func (w *World) ShipOutput(s *Ship) float64 { return w.ShipPower(s) * s.Staff() }

// hit takes damage off s. The share of its hull points that goes also takes that
// share of its crew and working automation modules (human).
// Colonists, passengers and soldiers come to no harm until the ship is lost,
// unless they are its crew.
func (w *World) hit(s *Ship, damage float64) {
	if s.HP -= damage; s.HP <= 0 {
		return
	}
	flown, share := s.Flown(), min(1, damage/s.Stats.HP)
	left, _ := s.Automation()
	s.Crew -= w.losses(s.Crew, share)
	s.AutomationLost += w.losses(left, share)
	if s.PrizeCrew() > 0 {
		s.Marines -= float64(w.losses(int(s.Marines), share))
		s.RobotMarines -= float64(w.losses(int(s.RobotMarines), share))
	}
	if flown && !s.Flown() {
		w.event(EventWarNews, -1, false, "%s has no crew or automation left to fly it", s.Name)
	}
}

// losses returns share of n, rounded up or down at random so that small losses
// add up right.
func (w *World) losses(n int, share float64) int {
	if n == 0 {
		return 0
	}
	return int(float64(n)*share + w.rand().Float64())
}

// drift has travelling ship s, which nobody can fly any more, keep the course
// it is on (human): it finishes the burn under way, but does not start to
// brake or leave warp. It reports whether that has lost s at once, in warp. A
// ship that is braking already still arrives.
func (w *World) drift(s *Ship) (lost bool) {
	tr := *s.Trip // a copy: the last known state of s may share the trip
	if f := tr.FTL; f != nil {
		switch {
		case w.Time < f.Engage():
			tr = f.Out
			tr.Target = w.Systems[f.From].FirstBody
		case w.Time < f.Exit():
			return true
		default:
			tr = f.In
		}
	}
	accelTime := tr.Cruise / tr.Accel
	if float64(tr.Arrive-w.Time) <= accelTime {
		return false
	}
	d := math.Hypot(tr.ToX-tr.FromX, tr.ToY-tr.FromY)
	ux, uy := (tr.ToX-tr.FromX)/d, (tr.ToY-tr.FromY)/d
	d = exitDistance(tr.FromX, tr.FromY, ux, uy, w.systemEdge(w.SystemOf(tr.Target)))
	tr.ToX, tr.ToY = tr.FromX+d*ux, tr.FromY+d*uy
	tr.Arrive = tr.Depart + Time(math.Ceil(accelTime/2+d/tr.Cruise))
	tr.Drift = true
	s.Trip, s.Task = &tr, Task{}

	kind, left := EventWarNews, ""
	if t := w.Towed(s); t != nil {
		trip := tr
		t.Trip, t.TowedBy, s.Towing = &trip, 0, 0
		left = fmt.Sprintf(". It let go of %s, which drifts too until it gets a new course", t.Name)
	} else if c := w.TowedHabitat(s); c != nil {
		c.TowedBy = 0
		left = fmt.Sprintf(". It let go of %s", c.Name)
	}
	if left != "" {
		kind = EventOutOfSupplies // that can still be saved
	}
	w.shipEvent(s, kind, -1, false, "%s has no crew or automation left to fly it and cannot brake. It will drift out of the system and be lost on %v%s",
		s.Name, tr.Arrive, left)
	return false
}

// exitDistance returns how far a flight from (x, y) toward the unit vector
// (ux, uy) goes until it is r from the origin; 0 if it starts beyond.
func exitDistance(x, y, ux, uy, r float64) float64 {
	pu := x*ux + y*uy
	return max(0, -pu+math.Sqrt(max(0, pu*pu-(x*x+y*y)+r*r)))
}

// systemEdge returns how far from its star system id ends, m: at its
// outermost orbit, or at the warp limit if that is farther out.
//
// ponytail: a drift in a planet's frame is measured from the planet, so it ends
// up to one orbit radius off.
func (w *World) systemEdge(id SystemID) float64 {
	edge := w.WarpLimit(id)
	for i := range w.Bodies {
		if w.Bodies[i].System != id {
			continue
		}
		r := 0.0
		for b := BodyID(i); b != NoBody; b = w.Bodies[b].Parent {
			o := &w.Bodies[b]
			r += o.Orbit.A*(1+o.Orbit.E) + o.BeltWidth/2
		}
		edge = max(edge, r)
	}
	return edge
}
