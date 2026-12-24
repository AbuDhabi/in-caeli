package sim

import "math"

// Gas giant harvesting: ships with a skimmer or a propellant refinery fill
// their own tanks in orbit of a gas or ice giant. See
// docs/design/ships.md#fuel.

// Propellant refining: a ship with a propellant refinery in orbit of a giant
// makes propellant from the giant's volatiles every day. Survey automation
// sends a ship low on propellant to a giant to refine when that refills it
// sooner than the flight to a colony, and its supplies still cover the
// way home afterwards.

// harvest runs s's refineries and skimmers for a day at the giant it
// orbits. What they make fills its propellant and warp fuel tanks. It
// returns the tonnes that go into them; with dry true it only reports them.
func (w *World) harvest(s *Ship, dry bool) (tanks float64) {
	if s.Trip != nil || !w.Bodies[s.Body].Kind.IsGiant() {
		return 0
	}
	k := w.Bodies[s.Body].Richness * w.ShipPower(s)
	fuel := min(s.Stats.Refine*k, max(0, s.Stats.Propellant-s.Propellant)/tonne)
	helium := min(s.Stats.Skim*k, max(0, s.Stats.WarpFuel-s.WarpFuel))
	if !dry {
		s.Propellant += fuel * tonne
		s.WarpFuel += helium
	}
	return fuel + helium
}

// refuelling reports whether s should stay at its giant to fill its tanks:
// tomorrow's harvest still puts a tonne or more into them, and its supplies, with supplyMargin,
// cover one more day and the trip home on full tanks. Without a home, only
// an uncrewed ship stays: a crewed ship's supplies cannot be planned
// without one. The trip home is planned to the nearest colony in any
// system, so a ship abroad can stay and refill for the FTL leg back; a
// skimmer counts as leaving with full warp tanks too.
func (w *World) refuelling(s *Ship, home *Colony) bool {
	if home != nil && s.Body == home.Body {
		return false
	}
	if w.harvest(s, true) < 1 {
		return false
	}
	if home == nil {
		return s.Crew == 0
	}
	t := *s
	t.Crew, t.Propellant = 0, s.Stats.Propellant
	if s.Stats.Skim > 0 {
		t.WarpFuel = s.Stats.WarpFuel
	}
	tr, _, err := w.PlanTrip(&t, home.Body)
	return err == nil && (s.Crew == 0 ||
		(float64(tr.Arrive-tr.Depart)/float64(Day)+1)*supplyMargin <= s.Supplies/float64(s.Crew))
}

// refuelGiant returns the surveyed giant in s's system where s can refine a
// full load of propellant soonest, if that is sooner than s reaches home,
// and its supplies (with supplyMargin) cover the trip there, the refining
// and the trip on to home. The trip on to home is planned on full tanks
// (and full warp tanks if a skimmer here can scoop helium-3), so a ship
// abroad can refine before the FTL leg back. Without a home, an uncrewed
// ship still gets the soonest giant: the sooner-than-home and supplies/back-to-home checks
// cannot apply.
func (w *World) refuelGiant(s *Ship, home *Colony) (BodyID, bool) {
	if s.Stats.Refine == 0 || home == nil && s.Crew > 0 {
		return NoBody, false
	}
	t := *s
	t.Crew = 0 // supplies are checked below, with the margin
	soonest := Time(math.MaxInt64)
	if home != nil {
		if direct, _, err := w.PlanTrip(&t, home.Body); err == nil {
			soonest = direct.Arrive
		}
	}
	best := NoBody
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if !b.Kind.IsGiant() || b.System != w.SystemOf(s.Body) || b.ID == s.Body || !w.Surveyed(b.ID) {
			continue
		}
		t := *s
		t.Crew = 0
		out, dv, err := w.PlanTrip(&t, b.ID)
		if err != nil {
			continue
		}
		need := (s.Stats.Propellant - s.Propellant + w.tripBurn(&t, &out, dv)) / tonne
		end := out.Arrive + Time(math.Ceil(need/(s.Stats.Refine*b.Richness)))*Day
		if end >= soonest {
			continue
		}
		if home != nil {
			t.Propellant, t.Body, t.Trip = s.Stats.Propellant, b.ID, nil
			if s.Stats.Skim > 0 {
				t.WarpFuel = s.Stats.WarpFuel
			}
			// PlanTrip departs now; the ship leaves after refining, so
			// the supplies check adds the wait to the flight time.
			back, _, err := w.PlanTrip(&t, home.Body)
			if err != nil || s.Crew > 0 && (float64(back.Arrive-w.Time)/float64(Day)+float64(end-w.Time)/float64(Day))*supplyMargin > s.Supplies/float64(s.Crew) {
				continue
			}
		}
		best, soonest = b.ID, end
	}
	return best, best != NoBody
}
