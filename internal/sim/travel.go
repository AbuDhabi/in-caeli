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
// where the target body will be at arrival, in the frame of Frame: a trip
// within a planet's moon system moves along with the planet, as a ship that
// leaves a planet keeps the planet's orbital velocity. See
// docs/design/ships.md.
type Trip struct {
	Target         BodyID
	Frame          BodyID  // body the coordinates are relative to; NoBody or a star for the system frame
	FromX, FromY   float64 // m, relative to Frame
	ToX, ToY       float64 // m, relative to Frame
	Depart, Arrive Time
	Accel          float64 // m/s², constant (the planner ignores mass lost to burning)
	Cruise         float64 // m/s, top speed
	Drift          bool    // nobody can brake: it ends where the ship leaves the system; Target is then only a body of that system
	FTL            *FTL    // set for a trip to another system; then the fields above span the whole trip
	Start          *Start  // where the ship came from; nil on the legs of FTL trips and in old saves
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
	case !tr.Drift && tau >= dur-accelTime:
		r := dur - tau
		return d - 0.5*a*r*r
	default:
		return 0.5*a*accelTime*accelTime + v*(tau-accelTime)
	}
}

// framePos returns where frame body f is at time t, m in the system frame.
// Stars count as the system frame.
func (w *World) framePos(f BodyID, t Time) (x, y float64) {
	if f == NoBody || w.Bodies[f].Kind == KindStar {
		return 0, 0
	}
	return w.BodyPosition(f, t)
}

// commonFrame returns the nearest body other than a star that both a and b
// orbit or are, or NoBody. A trip between them is planned in its frame.
func (w *World) commonFrame(a, b BodyID) BodyID {
	if a == NoBody {
		return NoBody
	}
	for f := b; f != NoBody && w.Bodies[f].Kind != KindStar; f = w.Bodies[f].Parent {
		for g := a; g != NoBody; g = w.Bodies[g].Parent {
			if g == f {
				return f
			}
		}
	}
	return NoBody
}

// TripPosition returns where trip tr is at time t, m in the system frame.
func (w *World) TripPosition(tr *Trip, t Time) (x, y float64) {
	fx, fy := w.framePos(tr.Frame, t)
	x, y = tr.position(t)
	return x + fx, y + fy
}

// TripDestination returns the end point of trip tr as it is seen at time t:
// in its frame's position at t, m in the system frame.
func (w *World) TripDestination(tr *Trip, t Time) (x, y float64) {
	fx, fy := w.framePos(tr.Frame, t)
	return tr.ToX + fx, tr.ToY + fy
}

// ShipPosition returns where ship s is at time t, in m in the frame of the
// system it is in (see ShipPlace).
func (w *World) ShipPosition(s *Ship, t Time) (x, y float64) {
	p := w.ShipPlace(s, t)
	return p.X, p.Y
}

// position returns where a sublight trip is at time t, m relative to its
// frame.
func (tr *Trip) position(t Time) (x, y float64) {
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
	return w.planTrip(s, target, nil)
}

// planTrip is PlanTrip for a ship that goes no faster than with, unless nil.
func (w *World) planTrip(s *Ship, target BodyID, with *pace) (Trip, float64, error) {
	if target < 0 || int(target) >= len(w.Bodies) {
		return Trip{}, 0, fmt.Errorf("no body %d", target)
	}
	if s.Trip == nil && s.Body == target {
		return Trip{}, 0, fmt.Errorf("%s is already at %s", s.Name, w.Bodies[target].Name)
	}
	if t := w.Tug(s); t != nil {
		return Trip{}, 0, fmt.Errorf("%s is in tow by %s", s.Name, t.Name)
	}
	if s.Propellant <= 0 {
		return Trip{}, 0, fmt.Errorf("%s has no propellant", s.Name)
	}
	a, dv := w.drive(s)
	if with != nil {
		a, dv = min(a, with.accel), min(dv, with.deltaV)
		slow := *s
		slow.Stats.WarpSpeed = min(s.Stats.WarpSpeed, with.warp)
		s = &slow
	}
	rock := s.Asteroid != 0
	t0 := w.Time
	p := w.ShipPlace(s, t0)
	var tr Trip
	var used float64
	var err error
	if !p.Warp && p.System == w.SystemOf(target) {
		from := s.Body
		if s.Trip != nil {
			from = s.Trip.Frame
		}
		frame := w.commonFrame(from, target)
		fx, fy := w.framePos(frame, t0)
		tr, used, err = w.sublight(s, p.X-fx, p.Y-fy, t0, target, frame, a, dv)
	} else if c := w.TowedHabitat(s); c != nil {
		return Trip{}, 0, fmt.Errorf("%s cannot take %s through warp", s.Name, c.Name)
	} else if rock {
		return Trip{}, 0, fmt.Errorf("%s cannot take an asteroid through warp", s.Name)
	} else {
		tr, used, err = w.planFTL(s, p, target, a, dv, t0)
	}
	if err != nil {
		return Trip{}, 0, err
	}
	if rock {
		used *= rockSlowdown // the ship pays what the trip costs without a rock
	}
	// A ship may always head for a colony of ours to restock, even if the crew
	// goes hungry on the way, but not with hungry passengers or soldiers.
	restock := s.awake() == 0 && (s.awakeTroops() == 0 || s.PrizeCrew() > 0) && w.ownAt(target, nil) != nil
	// Once the supplies are gone people starve wherever the ship is, so it may
	// go anywhere (human). At a colony of ours they are fed.
	starving := s.Eaters() > 0 && s.SupplyDays() < 1 && (s.Trip != nil || w.ownAt(s.Body, nil) == nil)
	if s.Eaters() > 0 && !restock && !starving && float64(tr.Arrive-tr.Depart)/float64(Day) > s.SupplyDays() {
		return Trip{}, 0, fmt.Errorf("%s has supplies for %.0f days; the trip takes %.0f days",
			s.Name, s.SupplyDays(), float64(tr.Arrive-tr.Depart)/float64(Day))
	}
	return tr, used, nil
}

// drive returns the acceleration, m/s², and the delta-v, m/s, that s can put
// into a trip with the propellant and load it has now.
func (w *World) drive(s *Ship) (a, dv float64) {
	cargo, st := w.carried(s), w.DriveStats(&s.Stats)
	a, dv = st.Acceleration(s.Propellant, cargo), tripDeltaVShare*st.DeltaV(s.Propellant, cargo)
	if s.Asteroid != 0 {
		// The rock throws out its own mass, slowly (decision, human).
		a, dv = a/(rockSlowdown*rockSlowdown), dv/rockSlowdown
	}
	return a, dv
}

// sublight plans a sublight flight from (x0, y0) at time t0 to target,
// with acceleration a and delta-v cap dv, in the frame of body frame (x0, y0
// are relative to it).
func (w *World) sublight(s *Ship, x0, y0 float64, t0 Time, target, frame BodyID, a, dv float64) (Trip, float64, error) {
	rel := func(t Time) (x, y float64) {
		tx, ty := w.BodyPosition(target, t)
		fx, fy := w.framePos(frame, t)
		return tx - fx, ty - fy
	}
	// g(T) is the trip time to the target's position at t0+T, minus T.
	g := func(T float64) float64 {
		tx, ty := rel(t0 + Time(T))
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
	arrive := t0 + Time(math.Ceil(hi))
	tx, ty := rel(arrive)
	dur, used, cruise := profile(math.Hypot(tx-x0, ty-y0), a, dv)
	return Trip{Target: target, Frame: frame, FromX: x0, FromY: y0, ToX: tx, ToY: ty,
		Depart: t0, Arrive: t0 + Time(math.Ceil(dur)), Accel: a, Cruise: cruise}, used, nil
}

// moveShips ends trips that have arrived. A ship visits a system when it
// drops out of warp there, before it reaches a body. Ships that nobody can
// fly drift out of the system and are lost. It runs every tick.
func (w *World) moveShips() {
	var lost []ShipID
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Trip != nil && !s.Trip.Drift && !s.Flown() && w.Tug(s) == nil && w.drift(s) {
			lost = append(lost, s.ID)
			if t := w.Towed(s); t != nil {
				lost = append(lost, t.ID)
			}
			continue
		}
		if s.Trip != nil && s.Trip.Drift {
			if w.Time >= s.Trip.Arrive {
				lost = append(lost, s.ID)
			}
			continue
		}
		if s.Trip != nil && s.Trip.FTL != nil && w.Time >= s.Trip.FTL.Exit() {
			w.visit(s.Trip.FTL.To)
		}
		if s.Trip != nil && w.Time >= s.Trip.Arrive {
			s.Body = s.Trip.Target
			s.Trip = nil
			w.deliverAsteroid(s)
			w.arriveHabitat(s)
			w.service(s) // now, so that it can leave again within the day
			w.visit(w.SystemOf(s.Body))
			w.shipEvent(s, EventShipArrived, -1, false, "%s arrived at %s", s.Name, w.Bodies[s.Body].Name)
		}
	}
	for _, id := range lost {
		s := w.Ship(id)
		text := s.Name + " is lost in interstellar space"
		if n := s.People(); n > 0 {
			text += fmt.Sprintf(" with %d aboard", n)
		}
		w.event(EventShipArrived, -1, false, "%s", text)
		w.dropShip(s)
	}
}

// DriveStats returns st with the thrust and exhaust velocity that known
// technologies give its sublight drives.
func (w *World) DriveStats(st *ClassStats) *ClassStats {
	m, ve := w.Modifier(ModDrive), w.Modifier(ModExhaust)
	if m == 1 && ve == 1 {
		return st
	}
	c := *st
	c.Thrust *= m
	c.ExhaustVelocity *= m * ve
	return &c
}

// sailShare is the share of the delta-v for leaving or reaching a body that
// a propulsion laser there gives a ship with a laser sail.
const sailShare = 0.5

// sailSaves returns the delta-v (m/s) of trip tr, about to start, that
// propulsion lasers give ship s: at the body it leaves while it speeds up, and
// at the target while it slows down.
func (w *World) sailSaves(s *Ship, tr *Trip) float64 {
	if !s.Stats.Sail {
		return 0
	}
	out, in := tr.Cruise, tr.Cruise // m/s gained at the start and lost at the end
	if tr.FTL != nil {
		out, in = tr.FTL.Out.Cruise, tr.FTL.In.Cruise
	}
	saved := 0.0
	if s.Trip == nil && w.sailLaserAt(s.Body) {
		saved += sailShare * out
	}
	if w.sailLaserAt(tr.Target) {
		saved += sailShare * in
	}
	return saved
}

// tripBurn returns the propellant (kg) ship s burns on trip tr, about to
// start, that PlanTrip says uses delta-v dv (m/s).
func (w *World) tripBurn(s *Ship, tr *Trip, dv float64) float64 {
	return w.DriveStats(&s.Stats).PropellantFor(dv-w.sailSaves(s, tr), s.Propellant, w.carried(s))
}

// sailLaserAt reports whether the player has a propulsion laser on body b
// that is not blockaded.
func (w *World) sailLaserAt(b BodyID) bool {
	return w.ownAt(b, func(c *Colony) bool { return !c.Blockaded && c.Has(PropulsionLaser) }) != nil
}

// MoveShip sends a ship to a body. A new course calls off what it was to do at
// the old target. A ship that has not left yet starts from where it is, as if
// it had not got the old order.
type MoveShip struct {
	Ship   ShipID
	Target BodyID

	pace *pace // of the fleet it travels with, or nil
}

func (c MoveShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if !s.Flown() {
		return fmt.Errorf("%s has no crew or automation left to fly it", s.Name)
	}
	from := w.parked(s)
	if from != s && c.Target == from.Body {
		return CancelOrder{Ship: s.ID}.apply(w)
	}
	tr, dv, err := w.planTrip(from, c.Target, c.pace)
	if err != nil {
		return err
	}
	if from.Trip == nil {
		tr.Start = &Start{Body: from.Body, Propellant: from.Propellant, WarpFuel: from.WarpFuel}
	} else if from.Trip.Start != nil {
		tr.Start = &Start{Body: from.Trip.Start.Body}
	}
	s.WarpFuel = from.WarpFuel + w.unusedWarpFuel(from)
	s.Propellant = from.Propellant - w.tripBurn(from, &tr, dv)
	if tr.FTL != nil {
		s.WarpFuel -= tr.FTL.Fuel
	}
	w.departHabitat(s)
	if s.Task.Kind == TaskScrap || s.deed() != nil {
		s.Task = Task{}
	}
	s.Body, s.Trip, s.Drop = NoBody, &tr, false
	if t := w.Towed(s); t != nil {
		// The towed ship flies the same trip.
		trip := tr
		t.Body, t.Trip = NoBody, &trip
	}
	return nil
}

// TripTarget returns the body s is flying to, or the body it orbits.
func (s *Ship) TripTarget() BodyID {
	if s.Trip != nil {
		return s.Trip.Target
	}
	return s.Body
}
