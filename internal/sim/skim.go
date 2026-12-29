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
	rate := s.Stats.Scoop * w.ShipOutput(s)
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
		base != nil && !w.feedsTrip(s, w.haven(s, base, false).Body) // on its way it would starve; more fuel makes it faster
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

// heliumReserve returns the warp fuel, t, that takes s from base's system to
// the nearest one where it knows it can get more: 0 if that is base's own, or
// if it knows none. With less, it could be stuck at base for good.
func (w *World) heliumReserve(s *Ship, base *Colony) float64 {
	home, reserve := w.SystemOf(base.Body), math.Inf(1)
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if !b.Kind.IsGiant() || w.SurveyOf(b.ID).Level < Observed || s.Stats.Scoop == 0 && w.ownAt(b.ID, (*Colony).refuels) == nil {
			continue
		}
		if b.System == home {
			return 0
		}
		reserve = min(reserve, warpEngageFuel+w.SystemDistance(home, b.System)*warpFuelPerLy)
	}
	if math.IsInf(reserve, 1) {
		return 0
	}
	return reserve
}

// fuelStop returns the body other than its own, in s's system or, with abroad
// true, in another that its warp fuel reaches, where s can have full tanks
// soonest: a colony of ours that has the fuel it needs or,
// with fuel scoops, a giant. With helium true it needs warp fuel, else
// propellant. Before it scoops, its supplies must cover the trip there, the
// scooping and the trip on to base.
func (w *World) fuelStop(s *Ship, base *Colony, helium, abroad bool) (BodyID, bool) {
	best, soonest := NoBody, Time(math.MaxInt64)
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if b.ID == s.Body || abroad == (b.System == w.SystemOf(s.Body)) || abroad && w.SurveyOf(b.ID).Level < Observed {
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
			helium := s.Stats.WarpFuel - s.WarpFuel
			if out.FTL != nil {
				helium += out.FTL.Fuel
			}
			need = max(need, helium)
			t.Body = b.ID
			rate := s.Stats.Scoop * w.ShipPower(&t) * s.Staff()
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

// topUp sends s, which has nothing better to do, to the nearest colony of ours
// in its system that has helium-3 if its warp fuel tanks are not full, for
// automation a (human). It reports whether s should go. A ship stays that is
// building or towing, that has soldiers aboard, that is at someone else's
// colony, or that fills its tanks where it is.
func (w *World) topUp(s *Ship, a *ShipAutomation) bool {
	if s.Stats.WarpFuel-s.WarpFuel < 1 || len(s.Queue) > 0 || w.tows(s) || w.Tug(s) != nil || s.Asteroid != 0 ||
		s.Soldiers() > 0 || w.harvest(s, true) > 0 {
		return false
	}
	for c := range w.ColoniesAt(s.Body) {
		if c.Owner != 0 {
			return false
		}
	}
	t := *s
	t.Stats.Scoop = 0 // only colonies
	to, ok := w.fuelStop(&t, nil, true, false)
	if ok {
		w.send(s, to, a, "to take on helium-3 at")
	}
	return ok
}

// refuelIdle runs daily: ships that no other automation runs, such as colony
// and construction ships, top up their helium-3. People aboard may be meant for
// the world they orbit, so a ship with colonists leaves only a colony of ours.
func (w *World) refuelIdle() {
	auto := ShipAutomation{Mode: Automatic}
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Manual || s.Trip != nil || s.Task.Kind != TaskNone || !s.Flown() || s.isSurveyor() || s.isLiner() || w.isFreighter(s) ||
			s.Stats.Attack > 0 || s.Stats.Tow && w.Research.Known[TechAsteroidCapture] ||
			s.Colonists > 0 && w.ownAt(s.Body, nil) == nil {
			continue
		}
		w.topUp(s, &auto)
	}
}
