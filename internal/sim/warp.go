package sim

import (
	"fmt"
	"math"
	"slices"
)

// Warp fuel use, t of helium-3 (docs/design/ships.md#ftl-travel).
const (
	warpEngageFuel = 1   // to engage the drive
	warpFuelPerLy  = 0.5 // per light-year in warp
)

// FTL holds the legs of a trip to another system: sublight out to the
// warp limit, warp in a straight line, sublight in to the target.
type FTL struct {
	From, To     SystemID
	FromX, FromY float64 // ly, galaxy frame: where the ship engages the drive
	ToX, ToY     float64 // ly: where it drops out of warp
	Out, In      Trip    // sublight legs in the frames of From and To; Out is empty when the trip starts in warp
	Fuel         float64 // t of helium-3 the warp uses
}

// Engage and Exit are when the ship enters and leaves warp.
func (f *FTL) Engage() Time { return f.Out.Arrive }
func (f *FTL) Exit() Time   { return f.In.Depart }

// Place is where something is: in a system (frame position in m) or in
// warp between systems (galaxy position only).
type Place struct {
	System SystemID // the system, or -1 in warp
	X, Y   float64  // m, system frame
	GX, GY float64  // ly, galaxy frame
	Warp   bool
}

// bodyPlace returns where body b is at time t.
func (w *World) bodyPlace(b BodyID, t Time) Place {
	sys := w.SystemOf(b)
	x, y := w.BodyPosition(b, t)
	gx, gy := w.GalaxyPosition(sys)
	return Place{System: sys, X: x, Y: y, GX: gx, GY: gy}
}

// ShipPlace returns where ship s is at time t.
func (w *World) ShipPlace(s *Ship, t Time) Place {
	tr := s.Trip
	if tr == nil {
		return w.bodyPlace(s.Body, t)
	}
	f := tr.FTL
	if f == nil {
		sys := w.SystemOf(tr.Target)
		x, y := w.TripPosition(tr, t)
		gx, gy := w.GalaxyPosition(sys)
		return Place{System: sys, X: x, Y: y, GX: gx, GY: gy}
	}
	switch {
	case t < f.Engage():
		x, y := w.TripPosition(&f.Out, t)
		gx, gy := w.GalaxyPosition(f.From)
		return Place{System: f.From, X: x, Y: y, GX: gx, GY: gy}
	case t < f.Exit():
		k := float64(t-f.Engage()) / float64(f.Exit()-f.Engage())
		return Place{System: -1, Warp: true, GX: f.FromX + k*(f.ToX-f.FromX), GY: f.FromY + k*(f.ToY-f.FromY)}
	}
	x, y := w.TripPosition(&f.In, t)
	gx, gy := w.GalaxyPosition(f.To)
	return Place{System: f.To, X: x, Y: y, GX: gx, GY: gy}
}

// InWarp reports whether ship s is in warp now.
func (w *World) InWarp(s *Ship) bool { return w.ShipPlace(s, w.Time).Warp }

// distance returns the distance between two places, m. Places in different
// systems or in warp are as far apart as their galaxy positions.
func distance(a, b Place) float64 {
	if !a.Warp && !b.Warp && a.System == b.System {
		return math.Hypot(a.X-b.X, a.Y-b.Y)
	}
	return math.Hypot(a.GX-b.GX, a.GY-b.GY) * LightYear
}

// planFTL plans a trip from place p to target in another system,
// departing at depart (w.Time for a real trip).
func (w *World) planFTL(s *Ship, p Place, target BodyID, a, dv float64, depart Time) (Trip, float64, error) {
	if s.Stats.WarpSpeed <= 0 {
		return Trip{}, 0, fmt.Errorf("%s has no warp drive", s.Name)
	}
	to := w.SystemOf(target)
	tx, ty := w.GalaxyPosition(to)
	d := math.Hypot(tx-p.GX, ty-p.GY) // ly
	fuel := d * warpFuelPerLy
	if !p.Warp {
		fuel += warpEngageFuel
	}
	if fuel > s.WarpFuel+w.unusedWarpFuel(s) {
		return Trip{}, 0, fmt.Errorf("%s needs %.0f t of warp fuel, has %.0f t", s.Name, fuel, s.WarpFuel)
	}
	ux, uy := 1.0, 0.0 // direction of travel in the galaxy (and every system) frame
	if d > 0 {
		ux, uy = (tx-p.GX)/d, (ty-p.GY)/d
	}
	f := FTL{From: p.System, To: to, FromX: p.GX, FromY: p.GY, ToX: tx, ToY: ty, Fuel: fuel}
	used := 0.0
	t := depart
	if !p.Warp {
		f.Out, used = w.leaveSystem(p, ux, uy, a, dv, t)
		t = f.Out.Arrive
	} else {
		f.Out = Trip{Target: NoBody, Frame: NoBody, Depart: t, Arrive: t}
	}
	exit := t + Time(math.Ceil(d/s.Stats.WarpSpeed*float64(Day)))
	// Drop out of warp at the warp limit on the side facing the start.
	lim := w.WarpLimit(to)
	in, u, err := w.sublight(s, -ux*lim, -uy*lim, exit, target, NoBody, a, dv/2)
	if err != nil {
		return Trip{}, 0, err
	}
	f.In = in
	return Trip{Target: target, Depart: depart, Arrive: in.Arrive, Accel: a, Cruise: max(f.Out.Cruise, in.Cruise),
		FTL: &f}, used + u, nil
}

// leaveSystem plans the flight from p straight toward (ux, uy) until outside
// the warp limit, and returns the delta-v (m/s) it uses.
func (w *World) leaveSystem(p Place, ux, uy, a, dv float64, depart Time) (Trip, float64) {
	lim := w.WarpLimit(p.System)
	pu := p.X*ux + p.Y*uy
	k := max(0, -pu+math.Sqrt(max(0, pu*pu-(p.X*p.X+p.Y*p.Y)+lim*lim)))
	dur, used, cruise := profile(k, a, dv/2)
	return Trip{Target: NoBody, Frame: NoBody, FromX: p.X, FromY: p.Y, ToX: p.X + k*ux, ToY: p.Y + k*uy,
		Depart: depart, Arrive: depart + Time(math.Ceil(dur)), Accel: a, Cruise: cruise}, used
}

// unusedWarpFuel returns the warp fuel the current trip of s has paid for
// but not burned yet; a new course gets it back.
func (w *World) unusedWarpFuel(s *Ship) float64 {
	if s.Trip == nil || s.Trip.FTL == nil {
		return 0
	}
	f := s.Trip.FTL
	switch {
	case w.Time < f.Engage():
		return f.Fuel
	case w.Time < f.Exit():
		k := float64(w.Time-f.Engage()) / float64(f.Exit()-f.Engage())
		return (1 - k) * math.Hypot(f.ToX-f.FromX, f.ToY-f.FromY) * warpFuelPerLy
	}
	return 0
}

// KnownGiant reports whether the player knows of a gas or ice giant in
// system id, where a ship with fuel scoops can take on helium-3.
func (w *World) KnownGiant(id SystemID) bool {
	return slices.ContainsFunc(w.Bodies, func(b Body) bool {
		return b.System == id && b.Kind.IsGiant() && w.SurveyOf(b.ID).Level >= Observed
	})
}

// visit marks a system as visited by the player.
func (w *World) visit(id SystemID) {
	if int(id) < len(w.Systems) && !w.Systems[id].Visited {
		w.Systems[id].Visited = true
		w.Systems[id].Detected = true
		w.event(EventSystemVisited, -1, false, "First visit to %s", w.Systems[id].Name)
	}
}

// SendToSystem sends a ship to the primary star of a system, generating
// the system first if needed.
type SendToSystem struct {
	Ship   ShipID
	System SystemID
}

func (c SendToSystem) apply(w *World) error {
	if err := w.EnsureSystem(c.System); err != nil {
		return err
	}
	return MoveShip{Ship: c.Ship, Target: w.Systems[c.System].FirstBody}.apply(w)
}
