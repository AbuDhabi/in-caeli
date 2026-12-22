package sim

import (
	"errors"
	"math"
)

// Gas giant harvesting. Helium-3 skimming: an automatic ship with a skimmer and a cargo bay flies
// from a spaceport to the surveyed giant that brings the most helium-3 per
// day of round trip, scoops until its hold is full, and brings the helium-3
// to the nearest spaceport, where it unloads, refuels and goes again. See
// docs/design/ships.md#helium-3-skimming.

// isSkimmer reports whether s works the helium-3 skimming loop.
func (s *Ship) isSkimmer() bool { return s.Stats.Skim > 0 && s.Stats.Cargo > 0 }

// giantDeposit returns body b's deposit of r that ships can harvest from
// orbit, or nil if b is not a giant or has none left.
func giantDeposit(b *Body, r Resource) *Deposit {
	if b.Kind != KindGasGiant && b.Kind != KindIceGiant {
		return nil
	}
	for i := range b.Deposits {
		if d := &b.Deposits[i]; d.Resource == r && d.Amount > 0 {
			return d
		}
	}
	return nil
}

// skimStep runs daily after logistics: skimmers scoop, unload at their
// spaceport, and idle automatic skimmers start the next round. A manual
// skimmer finishes its round but starts no new one.
func (w *World) skimStep() {
	for i := range w.Ships {
		s := &w.Ships[i]
		if !s.isSkimmer() || s.Trip != nil || w.Tug(s) != nil || w.Towed(s) != nil {
			continue
		}
		switch s.Task.Kind {
		case TaskSkim:
			w.skim(s)
		case TaskSkimReturn:
			c := &w.Colonies[s.Task.Colony]
			s.Task = Task{}
			if s.Body == c.Body && c.Owner == 0 {
				he := s.Cargo[Helium3]
				w.handle(s, c, s.Load())
				for r, t := range s.Cargo {
					c.Stock.Add(Resource(r), t)
				}
				s.Cargo = Stockpile{}
				w.event(EventLogistics, c.ID, true, "%s: %s unloads %.0f t of helium-3", c.Name, s.Name, he)
			}
		}
		if s.Task.Kind == TaskNone && !s.Manual && (s.Crew > 0 || s.Stats.Automated) {
			w.startSkim(s)
		}
	}
}

// skim keeps s at its giant while the skimmers fill its hold (see
// harvest), or sends it home when the hold is full, the deposit is gone, or
// tomorrow's load or one more day's supplies would keep it from getting
// home.
func (w *World) skim(s *Ship) {
	if giantDeposit(&w.Bodies[s.Body], Helium3) != nil && s.Stats.Cargo/tonne-s.Load() >= 1 {
		if _, hold := w.harvest(s, true); w.canBringHome(s, hold) {
			return
		}
	}
	if err := w.skimHome(s); err != nil {
		w.event(EventLogistics, -1, true, "%s cannot bring its helium-3 home: %v", s.Name, err)
	}
}

// canBringHome reports whether s, with extra t more cargo aboard and one
// more day spent, can still reach the nearest spaceport with its supplies
// (and supplyMargin to spare).
func (w *World) canBringHome(s *Ship, extra float64) bool {
	home := w.restockColony(s)
	if home == nil {
		return false
	}
	if home.Body == s.Body {
		return true
	}
	t := *s
	t.Crew = 0 // supplies are checked here, with the margin
	t.Cargo[Helium3] += extra
	tr, _, err := w.PlanTrip(&t, home.Body)
	if err != nil {
		return false
	}
	return s.Crew == 0 || (float64(tr.Arrive-tr.Depart)/float64(Day)+1)*supplyMargin <= s.Supplies/float64(s.Crew)
}

var errNoSpaceport = errors.New("no spaceport in its system")

// skimHome sends s to the nearest spaceport to unload.
func (w *World) skimHome(s *Ship) error {
	home := w.restockColony(s)
	s.Task = Task{}
	if home == nil {
		return errNoSpaceport
	}
	if home.Body != s.Body {
		if err := (MoveShip{Ship: s.ID, Target: home.Body}).apply(w); err != nil {
			return err
		}
	}
	s.Task = Task{Kind: TaskSkimReturn, Colony: home.ID}
	return nil
}

// startSkim gives idle skimmer s its next job: from a spaceport, a round
// to the best giant; at a giant it can scoop and still get home from, the
// rest of a round; anywhere else, the way back to a spaceport.
func (w *World) startSkim(s *Ship) {
	home := w.restockColony(s)
	if home == nil {
		return
	}
	if s.Body != home.Body {
		if giantDeposit(&w.Bodies[s.Body], Helium3) != nil && s.Load() < s.Stats.Cargo/tonne-1 && w.canBringHome(s, 0) {
			s.Task = Task{Kind: TaskSkim}
			return
		}
		w.skimHome(s) // an error here only means it stays put; tried again tomorrow
		return
	}
	g, ok := w.bestGiant(s, home)
	if !ok {
		return
	}
	if (MoveShip{Ship: s.ID, Target: g}).apply(w) == nil {
		s.Task = Task{Kind: TaskSkim}
		w.event(EventLogistics, home.ID, true, "%s leaves to skim helium-3 at %s", s.Name, w.Bodies[g].Name)
	}
}

// bestGiant returns the surveyed giant in s's system with helium-3 left
// whose round from home (there, fill the hold, back) brings the most
// helium-3 per day. A load that the trip back or the crew's supplies (with
// supplyMargin) cannot carry is halved until it fits.
func (w *World) bestGiant(s *Ship, home *Colony) (BodyID, bool) {
	room := s.Stats.Cargo/tonne - s.Load()
	best, bestRate := NoBody, 0.0
	for i := range w.Bodies {
		b := &w.Bodies[i]
		d := giantDeposit(b, Helium3)
		if d == nil || b.System != w.SystemOf(s.Body) || b.ID == s.Body || !w.DepositsKnown(b.ID) {
			continue
		}
		t := *s
		t.Crew = 0 // supplies are checked below, with the margin
		out, dv, err := w.PlanTrip(&t, b.ID)
		if err != nil {
			continue
		}
		t.Propellant -= w.tripBurn(&t, &out, dv)
		for load := min(room, d.Amount); load >= 1; load /= 2 {
			end := out.Arrive + Time(math.Ceil(load/(s.Stats.Skim/d.Access)))*Day
			t.Cargo[Helium3] = s.Cargo[Helium3] + load
			back, err := w.tripFrom(&t, b.ID, end, home.Body)
			days := float64(back.Arrive-w.Time) / float64(Day)
			if err != nil || s.Crew > 0 && days*supplyMargin > s.Supplies/float64(s.Crew) {
				continue
			}
			if r := load / days; r > bestRate {
				best, bestRate = b.ID, r
			}
			break
		}
	}
	return best, best != NoBody
}

// tripFrom plans s's sublight trip from body from at time t0 to body to,
// with the propellant and load s has now.
func (w *World) tripFrom(s *Ship, from BodyID, t0 Time, to BodyID) (Trip, error) {
	frame := w.commonFrame(from, to)
	x, y := w.BodyPosition(from, t0)
	fx, fy := w.framePos(frame, t0)
	cargo, st := s.Load()*tonne, w.DriveStats(&s.Stats)
	tr, _, err := w.sublight(s, x-fx, y-fy, t0, to, frame,
		st.Acceleration(s.Propellant, cargo), tripDeltaVShare*st.DeltaV(s.Propellant, cargo))
	return tr, err
}

// Propellant refining: a ship with a propellant refinery in orbit of a giant
// makes propellant from the giant's volatiles every day. Survey automation
// sends a ship low on propellant to a giant to refine when that refills it
// sooner than the flight to a spaceport, and its supplies still cover the
// way home afterwards.

// harvest runs s's refineries and skimmers for a day at the giant it
// orbits. What they make fills its propellant and warp fuel tanks first,
// then its hold, unless it is on another job (a freighter's delivery, say).
// It returns the tonnes that go into the tanks and into the hold; with dry
// true it only reports them.
func (w *World) harvest(s *Ship, dry bool) (tanks, hold float64) {
	if s.Trip != nil || s.Stats.Refine == 0 && s.Stats.Skim == 0 {
		return 0, 0
	}
	b := &w.Bodies[s.Body]
	room := 0.0
	if s.Task.Kind == TaskNone || s.Task.Kind == TaskSkim {
		room = s.Stats.Cargo/tonne - s.Load()
	}
	// from: the deposit; rate: t/day at access 1; tank, capacity and unit:
	// what the ship holds and can hold, in units of unit t; to: the good
	// that goes into the hold.
	run := func(from Resource, rate float64, tank *float64, capacity, unit float64, to Resource) {
		d := giantDeposit(b, from)
		if d == nil || rate == 0 {
			return
		}
		made := min(rate/d.Access, d.Amount)
		inTank := min(made, max(0, capacity-*tank)*unit)
		inHold := max(0, min(made-inTank, room-hold))
		tanks += inTank
		hold += inHold
		if !dry {
			d.Amount -= inTank + inHold
			*tank += inTank / unit
			s.Cargo.Add(to, inHold)
		}
	}
	pw := w.ShipPower(s)
	run(Volatiles, s.Stats.Refine*pw, &s.Propellant, s.Stats.Propellant, 1.0/tonne, Propellant)
	run(Helium3, s.Stats.Skim*pw, &s.WarpFuel, s.Stats.WarpFuel, 1, Helium3)
	return tanks, hold
}

// refuelling reports whether s should stay at its giant to fill its tanks:
// tomorrow's harvest still puts a tonne or more into them, and its supplies, with supplyMargin,
// cover one more day and the trip home on full tanks. Without a home, only
// an uncrewed ship stays: a crewed ship's supplies cannot be planned
// without one. The trip home is planned to the nearest spaceport in any
// system, so a ship abroad can stay and refill for the FTL leg back; a
// skimmer at a helium-3 giant counts as leaving with full warp tanks too.
func (w *World) refuelling(s *Ship, home *Colony) bool {
	if home != nil && s.Body == home.Body {
		return false
	}
	if tanks, _ := w.harvest(s, true); tanks < 1 {
		return false
	}
	if home == nil {
		return s.Crew == 0
	}
	t := *s
	t.Crew, t.Propellant = 0, s.Stats.Propellant
	if s.Stats.Skim > 0 && giantDeposit(&w.Bodies[s.Body], Helium3) != nil {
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
		d := giantDeposit(b, Volatiles)
		if d == nil || b.System != w.SystemOf(s.Body) || b.ID == s.Body || !w.DepositsKnown(b.ID) {
			continue
		}
		t := *s
		t.Crew = 0
		out, dv, err := w.PlanTrip(&t, b.ID)
		if err != nil {
			continue
		}
		need := (s.Stats.Propellant - s.Propellant + w.tripBurn(&t, &out, dv)) / tonne
		end := out.Arrive + Time(math.Ceil(need/(s.Stats.Refine/d.Access)))*Day
		if end >= soonest {
			continue
		}
		if home != nil {
			t.Propellant, t.Body, t.Trip = s.Stats.Propellant, b.ID, nil
			if s.Stats.Skim > 0 && giantDeposit(b, Helium3) != nil {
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
