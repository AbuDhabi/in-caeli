package sim

import (
	"fmt"
	"math"
)

// tripDeltaVShare is the share of a ship's delta-v a trip may use, so it
// keeps enough to come back.
const tripDeltaVShare = 0.5

// maxTrip is the longest trip the planner looks at.
const maxTrip = 100 * Year

// Trip is a sublight flight in a straight line from one point to the point
// where the target body will be at arrival. See docs/design/ships.md.
type Trip struct {
	Target         BodyID
	FromX, FromY   float64 // m, system frame
	ToX, ToY       float64 // m
	Depart, Arrive Time
	Accel          float64 // m/s², constant (the planner ignores mass lost to burning)
	Cruise         float64 // m/s, top speed
}

// profile returns the brachistochrone trip over distance d (m) with
// acceleration a (m/s²) and a delta-v cap dv (m/s): duration (s), delta-v
// used (m/s) and top speed (m/s). Without the cap the ship accelerates to
// the midpoint and decelerates; with it the ship coasts at dv/2.
func profile(d, a, dv float64) (dur, used, cruise float64) {
	if d <= 0 {
		return 0, 0, 0
	}
	full := 2 * math.Sqrt(d*a)
	if full <= dv {
		return 2 * math.Sqrt(d/a), full, full / 2
	}
	cruise = dv / 2
	accelTime := cruise / a
	accelDist := cruise * cruise / (2 * a)
	return 2*accelTime + (d-2*accelDist)/cruise, dv, cruise
}

// distanceAt returns how far along the trip (m) the ship is tau seconds
// after departure.
func (tr *Trip) distanceAt(tau float64) float64 {
	d := math.Hypot(tr.ToX-tr.FromX, tr.ToY-tr.FromY)
	dur := float64(tr.Arrive - tr.Depart)
	tau = min(max(tau, 0), dur)
	a, v := tr.Accel, tr.Cruise
	accelTime := v / a
	switch {
	case tau <= accelTime:
		return 0.5 * a * tau * tau
	case tau >= dur-accelTime:
		r := dur - tau
		return d - 0.5*a*r*r
	default:
		return 0.5*a*accelTime*accelTime + v*(tau-accelTime)
	}
}

// ShipPosition returns where ship s is at time t, in m in the system frame.
func (w *World) ShipPosition(s *Ship, t Time) (x, y float64) {
	if s.Trip == nil {
		return w.BodyPosition(s.Body, t)
	}
	tr := s.Trip
	d := math.Hypot(tr.ToX-tr.FromX, tr.ToY-tr.FromY)
	if d == 0 {
		return tr.ToX, tr.ToY
	}
	f := tr.distanceAt(float64(t-tr.Depart)) / d
	return tr.FromX + f*(tr.ToX-tr.FromX), tr.FromY + f*(tr.ToY-tr.FromY)
}

// PlanTrip plans a trip for ship s from where it is now to target, and
// returns the delta-v it uses (m/s). The target moves on its orbit, so the
// planner finds the arrival time T where the trip to the target's position
// at T takes exactly T. Fixed-point iteration diverges when the target is
// faster than the ship, so it brackets the root and bisects instead.
func (w *World) PlanTrip(s *Ship, target BodyID) (Trip, float64, error) {
	if target < 0 || int(target) >= len(w.Bodies) {
		return Trip{}, 0, fmt.Errorf("no body %d", target)
	}
	if s.Trip == nil && s.Body == target {
		return Trip{}, 0, fmt.Errorf("%s is already at %s", s.Name, w.Bodies[target].Name)
	}
	if s.Propellant <= 0 {
		return Trip{}, 0, fmt.Errorf("%s has no propellant", s.Name)
	}
	cargo := s.Cargo.Total() * tonne
	a := s.Stats.Acceleration(s.Propellant, cargo)
	dv := tripDeltaVShare * s.Stats.DeltaV(s.Propellant, cargo)
	x0, y0 := w.ShipPosition(s, w.Time)
	// g(T) is the trip time to the target's position at now+T, minus T.
	g := func(T float64) float64 {
		tx, ty := w.BodyPosition(target, w.Time+Time(T))
		dur, _, _ := profile(math.Hypot(tx-x0, ty-y0), a, dv)
		return dur - T
	}
	lo, hi, step := 0.0, 0.0, float64(Day)
	for g(hi) > 0 {
		lo, hi = hi, hi+step
		step *= 1.5
		if hi > float64(maxTrip) {
			return Trip{}, 0, fmt.Errorf("%s cannot reach %s", s.Name, w.Bodies[target].Name)
		}
	}
	for hi-lo > 1 {
		if mid := (lo + hi) / 2; g(mid) > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	arrive := w.Time + Time(math.Ceil(hi))
	tx, ty := w.BodyPosition(target, arrive)
	dur, used, cruise := profile(math.Hypot(tx-x0, ty-y0), a, dv)
	tr := Trip{Target: target, FromX: x0, FromY: y0, ToX: tx, ToY: ty,
		Depart: w.Time, Arrive: w.Time + Time(math.Ceil(dur)), Accel: a, Cruise: cruise}
	if s.Crew > 0 && float64(tr.Arrive-tr.Depart)/float64(Day) > s.Supplies/float64(s.Crew) {
		return Trip{}, 0, fmt.Errorf("%s has supplies for %.0f days; the trip takes %.0f days",
			s.Name, s.Supplies/float64(s.Crew), float64(tr.Arrive-tr.Depart)/float64(Day))
	}
	return tr, used, nil
}

// moveShips ends trips that have arrived. It runs every tick.
func (w *World) moveShips() {
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Trip != nil && w.Time >= s.Trip.Arrive {
			s.Body = s.Trip.Target
			s.Trip = nil
			w.event(EventShipArrived, -1, false, "%s arrived at %s", s.Name, w.Bodies[s.Body].Name)
		}
	}
}

// MoveShip sends a ship to a body.
type MoveShip struct {
	Ship   ShipID
	Target BodyID
}

func (c MoveShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	tr, dv, err := w.PlanTrip(s, c.Target)
	if err != nil {
		return err
	}
	s.Propellant -= s.Stats.PropellantFor(dv, s.Propellant, s.Cargo.Total()*tonne)
	s.Body, s.Trip = NoBody, &tr
	return nil
}

// TripTarget returns the body s is flying to, or the body it orbits.
func (s *Ship) TripTarget() BodyID {
	if s.Trip != nil {
		return s.Trip.Target
	}
	return s.Body
}
