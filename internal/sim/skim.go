package sim

import "math"

// Refuelling at gas and ice giants. See docs/design/ships.md#fuel.

// harvest runs s's fuel scoops for a day at the giant it orbits: each fills
// both the propellant and the warp fuel tanks. It returns the tonnes that go
// into them; with dry true it only reports them.
func (w *World) harvest(s *Ship, dry bool) (tanks float64) {
	if s.Trip != nil || !w.Bodies[s.Body].Kind.IsGiant() {
		return 0
	}
	rate := s.Stats.Scoop * w.ShipPower(s)
	fuel := min(rate, max(0, s.Stats.Propellant-s.Propellant)/tonne)
	helium := min(rate, max(0, s.Stats.WarpFuel-s.WarpFuel))
	if !dry {
		s.Propellant += fuel * tonne
		s.WarpFuel += helium
	}
	return fuel + helium
}

// refuelling reports whether s should stay at its giant to fill its tanks:
// tomorrow's harvest still puts a tonne or more into them, and its supplies,
// with supplyMargin, cover one more day and the trip to base on full tanks.
// Without a base, only an uncrewed ship stays: a crewed ship's supplies
// cannot be planned without one.
func (w *World) refuelling(s *Ship, base *Colony) bool {
	if base != nil && s.Body == base.Body || w.harvest(s, true) < 1 {
		return false
	}
	return s.Crew == 0 || w.suppliesReach(s, s.Body, w.Time+Day, base) ||
		base != nil && !w.feedsTrip(s, w.haven(s, base).Body) // on its way it would starve; more fuel makes it faster
}

// suppliesReach reports whether the supplies of s, with supplyMargin, last
// until it reaches base, if it leaves body from at time t with full tanks.
func (w *World) suppliesReach(s *Ship, from BodyID, t Time, base *Colony) bool {
	if base == nil {
		return false
	}
	c := *s
	c.Crew, c.Body, c.Trip = 0, from, nil // supplies are checked here, with the margin
	c.Propellant, c.WarpFuel = s.Stats.Propellant, s.Stats.WarpFuel
	// PlanTrip departs now, so the wait until t is added to its flight time.
	back, _, err := w.PlanTrip(&c, base.Body)
	return err == nil && float64(back.Arrive-w.Time+t-w.Time)/float64(Day)*supplyMargin <= s.Supplies/float64(s.Crew)
}

// fuelStop returns the body in s's system, other than its own, where s can
// have full tanks soonest: a colony of ours that has the fuel it needs or,
// with fuel scoops, a giant. With helium true it needs warp fuel, else
// propellant. Before it scoops, its supplies must cover the trip there, the
// scooping and the trip on to base.
func (w *World) fuelStop(s *Ship, base *Colony, helium bool) (BodyID, bool) {
	best, soonest := NoBody, Time(math.MaxInt64)
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if b.System != w.SystemOf(s.Body) || b.ID == s.Body {
			continue
		}
		depot := (b.Kind.IsGiant() || !helium) && w.ownAt(b.ID, (*Colony).refuels) != nil
		if !depot && (s.Stats.Scoop == 0 || !b.Kind.IsGiant()) || depot && !w.feedsTrip(s, b.ID) {
			continue
		}
		t := *s
		t.Crew = 0 // supplies are checked below, with the margin
		out, dv, err := w.PlanTrip(&t, b.ID)
		if err != nil {
			continue
		}
		end := out.Arrive
		if !depot {
			need := (s.Stats.Propellant - s.Propellant + w.tripBurn(&t, &out, dv)) / tonne
			need = max(need, s.Stats.WarpFuel-s.WarpFuel)
			t.Body = b.ID
			rate := s.Stats.Scoop * w.ShipPower(&t)
			if rate <= 0 {
				continue
			}
			end += Time(math.Ceil(need/rate)) * Day
		}
		if end >= soonest || !depot && s.Crew > 0 && !w.suppliesReach(s, b.ID, end, base) {
			continue
		}
		best, soonest = b.ID, end
	}
	return best, best != NoBody
}
