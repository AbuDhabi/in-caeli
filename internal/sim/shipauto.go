package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// ShipAutomation is an automation setting for ships of one kind.
type ShipAutomation struct {
	Mode      AutoMode
	Proposals []ShipProposal // Advised mode
}

// ShipProposal is a trip that automation proposes.
type ShipProposal struct {
	Ship   ShipID
	Target BodyID
	Rock   bool // the ship first captures a rock where it is
}

// propose adds trip p of ship s to the proposals. Out of contact s cannot ask.
func (a *ShipAutomation) propose(s *Ship, p ShipProposal) {
	if s.Silent == nil {
		a.Proposals = append(a.Proposals, p)
	}
}

// TaskKind is what a ship is doing, or is to do where it is flying to.
type TaskKind uint8

const (
	TaskNone     TaskKind = iota
	TaskResettle          // a liner carrying passengers to Colony
	TaskScrap             // flying to Colony's shipyard to be scrapped
	TaskHaul              // pushing a captured asteroid
	TaskClone             // building a copy of itself at a belt
	TaskColonize          // flying to a body to found a colony there
	TaskTrade             // a freighter taking goods to Colony, or empty and going to load there

	// Orders for the arrival, see OnArrival.
	TaskSettle     // settle the people aboard at Colony
	TaskBoard      // load people from Colony
	TaskUnload     // unload goods at Colony
	TaskLoadGoods  // load goods from Colony
	TaskLand       // land the soldiers aboard at Colony
	TaskLoadTroops // load soldiers in units Unit from Colony
	TaskCapture    // capture an asteroid or comet
	TaskCopy       // start a copy of itself
	TaskTow        // take habitat Colony in tow
	TaskBombard    // only in older saves, see Load
	TaskDeploy     // deploy as an atmospheric processor
	TaskDrop       // land the soldiers aboard at the enemy colony there
	TaskRefuel     // refuel the other ships there
)

// Task is a ship's current job.
type Task struct {
	Kind   TaskKind
	Colony ColonyID
	Unit   Unit // of soldiers to load
}

// isSurveyor reports whether s does survey work (and nothing else).
func (s *Ship) isSurveyor() bool {
	return s.Stats.Survey > 0 && s.Stats.Colonists == 0
}

// surveyAutomation runs daily: each idle survey ship whose body is already
// surveyed goes to the nearest unsurveyed body no other survey ship is
// heading for, in its own system first; an FTL surveyor with no unsurveyed
// body left there scouts a detected system it can survey and get back from,
// which it looks for only every ftlSearchDays after a search in vain if it can wait.
// The ship's own automation acts, so it needs no contact.
func (w *World) surveyAutomation() {
	a := &w.SurveyAuto
	a.Proposals = a.Proposals[:0]
	if a.Mode == Manual {
		return
	}
	claimed := w.enemyLasers()
	ftl := map[ftlKey]bool{}
	for _, s := range w.Ships {
		if !s.isSurveyor() {
			continue
		}
		if s.Trip != nil {
			if !s.Trip.Drift {
				claimed[s.Trip.Target] = true
			}
		} else if !w.surveyDone(s.Body) {
			claimed[s.Body] = true
		}
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !s.isSurveyor() || s.Manual || s.Task.Kind == TaskHaul || s.Task.Kind == TaskClone || s.Trip != nil || !w.surveyDone(s.Body) || !s.Flown() {
			continue
		}
		home := w.restockColony(s)
		base := w.surveyBase(s, false) // nearest colony of ours, any system; home when home != nil
		if w.refuel(s, base, a) {
			continue
		}
		if target, ok := w.nearestUnsurveyed(s, claimed, home); ok {
			claimed[target] = true
			w.send(s, target, a, "to survey")
			continue
		}
		// Planning trips to every body in reach is slow. After a search in vain, a
		// ship at its base, or one that uses no supplies, loses nothing by waiting.
		// ponytail: Advised still searches daily, as proposals are made anew each day.
		patient := a.Mode == Automatic && (base != nil && s.Body == base.Body || s.Eaters() == 0)
		search := base != nil && !(patient && w.Time < s.NextSearch)
		thirsty := s.Stats.WarpFuel-s.WarpFuel >= 1
		if s.Stats.WarpSpeed > 0 && (search || thirsty) && len(w.CutOff(s)) == 0 {
			if thirsty {
				if to, ok := w.fuelStop(s, base, true, false); ok {
					w.send(s, to, a, "to take on helium-3 at")
					continue
				}
			}
			if search {
				if target, ok := w.nearestFTLTarget(s, claimed, base, ftl); ok {
					claimed[target] = true
					w.send(s, target, a, "to survey")
					continue
				}
				if w.heliumAbroad(s, claimed, base, a, ftl) {
					continue
				}
				// Each system has its own day, so that not all ships search at once.
				s.NextSearch = w.Time + (ftlSearchDays-(w.Time/Day+Time(w.SystemOf(s.Body)))%ftlSearchDays)*Day
			}
		}
		w.restock(s, base, a) // nothing to survey
	}
}

// enemyLasers returns the bodies under the fire of an enemy defense laser.
func (w *World) enemyLasers() map[BodyID]bool {
	at := map[BodyID]bool{}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if p := w.polity(c.Owner); p != nil && p.War && w.lasing(c) {
			at[c.Body] = true
		}
	}
	return at
}

// heliumAbroad sends s to another system for helium-3, and reports whether it
// did. It stays if even full tanks would bring nothing to survey into reach.
func (w *World) heliumAbroad(s *Ship, claimed map[BodyID]bool, base *Colony, a *ShipAutomation, ftl map[ftlKey]bool) bool {
	if s.Stats.WarpFuel-s.WarpFuel < 1 || math.IsInf(w.heliumFrom(s, w.SystemOf(s.Body)), 1) {
		return false
	}
	full := *s
	full.WarpFuel = s.Stats.WarpFuel
	if _, ok := w.nearestFTLTarget(&full, claimed, base, ftl); !ok {
		return false // first, as ftl knows the answer for others with full tanks
	}
	to, ok := w.fuelStop(s, base, true, true)
	if !ok {
		return false
	}
	w.send(s, to, a, "to take on helium-3 at")
	return true
}

// refuel has idle ship s fill its tanks if they are low, for automation a,
// and reports whether that keeps it from other work: in its system if it
// can, else at the nearest refinery it is wellSupplied for, else it at least
// restocks at a colony.
func (w *World) refuel(s *Ship, base *Colony, a *ShipAutomation) bool {
	if w.refuelling(s, base) {
		return true
	}
	if !w.lowFuel(s) {
		return false
	}
	to, ok := w.fuelStop(s, base, false, false)
	depot := w.surveyBase(s, true)
	if !ok && depot != nil && w.wellSupplied(s, depot) {
		to, ok = depot.Body, true
	}
	if !ok && base != nil {
		to, ok = w.haven(s, base, false).Body, true
		if to == s.Body { // nothing better than here, where there is no propellant
			if to, ok = w.fuelStop(s, base, true, true); !ok && depot != nil && w.feedsTrip(s, depot.Body) {
				to, ok = depot.Body, true
			}
		}
	}
	if ok && to != s.Body {
		w.send(s, to, a, "to refuel at")
	}
	return true
}

// feedsTrip reports whether the supplies of s, with supplyMargin, last for
// the trip to target. A ship may set out for a colony of ours without them,
// but automation must not starve a crew that another colony could feed.
func (w *World) feedsTrip(s *Ship, target BodyID) bool {
	if s.Eaters() == 0 || s.Body == target {
		return true
	}
	tr, _, err := w.PlanTrip(s, target)
	return err == nil && s.lasts(tr.Arrive-w.Time)
}

// wellSupplied reports whether s can go to colony c without starving on the
// way or, for want of helium-3, being stuck there.
func (w *World) wellSupplied(s *Ship, c *Colony) bool {
	if s.Body == c.Body {
		return true
	}
	tr, _, err := w.PlanTrip(s, c.Body)
	if err != nil || !w.feedsTrip(s, c.Body) {
		return false
	}
	return tr.FTL == nil || s.WarpFuel-tr.FTL.Fuel >= w.heliumReserve(s, c)
}

// haven returns where s should restock: base, the nearest colony, if it is
// wellSupplied for the trip there. Else it is the colony it reaches soonest
// of those it is wellSupplied for, or without one of all. A warp trip to the
// next system can be faster than a slow one across this one. With contact
// true, only colonies in contact count.
func (w *World) haven(s *Ship, base *Colony, contact bool) *Colony {
	if w.wellSupplied(s, base) {
		return base
	}
	best, bestGood, soonest := base, false, Time(math.MaxInt64)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Blockaded || w.UnderWay(c) || contact && c.Silent != nil {
			continue
		}
		tr, _, err := w.PlanTrip(s, c.Body)
		if err != nil {
			continue
		}
		if g := w.wellSupplied(s, c); g && !bestGood || g == bestGood && tr.Arrive < soonest {
			best, bestGood, soonest = c, g, tr.Arrive
		}
	}
	return best
}

// restock sends s, which has nothing to do, back into contact, or to base if
// it is short of what base has. A ship at its base is serviced daily.
func (w *World) restock(s *Ship, base *Colony, a *ShipAutomation) {
	if w.returnToContact(s, a) || w.topUp(s, a) {
		return
	}
	if base != nil && s.Body != base.Body {
		base = w.haven(s, base, false)
	}
	if base != nil && s.Body != base.Body && (s.Supplies < s.Stats.Supplies || base.Has(Refinery) && s.Propellant < s.Stats.Propellant) {
		w.send(s, base.Body, a, "to restock at")
	}
}

// send proposes or sends ship s to body target; why says what for,
// such as "to survey". A ship that has to keep its system in contact stays.
func (w *World) send(s *Ship, target BodyID, a *ShipAutomation, why string) {
	if w.keepsLink(s, target) {
		return
	}
	if a.Mode == Advised {
		a.propose(s, ShipProposal{Ship: s.ID, Target: target})
		return
	}
	from := w.SystemOf(s.Body)
	if (MoveShip{Ship: s.ID, Target: target}).apply(w) != nil {
		return
	}
	where := w.Bodies[target].Name
	if to := w.SystemOf(target); to != from {
		where += " in " + w.Systems[to].Name
	}
	w.shipEvent(s, EventLogistics, -1, true, "%s leaves %s %s", s.Name, why, where)
}

// supplyMargin is how much more supply a crewed survey ship must carry than
// its planned trips and survey need.
const supplyMargin = 1.2

// A trip may use half of a ship's remaining delta-v, so a ship that flies
// from survey to survey slows down with every trip. Survey automation sends
// a ship to restock once its delta-v falls below refuelDeltaV of a full
// tank's, and does not send a ship that uses no supplies, which would limit
// it, on a trip longer than maxUncrewedSurvey.
const (
	refuelDeltaV      = 0.4
	maxUncrewedSurvey = Year
	ftlSearchDays     = 10 // days between searches of other systems by a ship that can wait
)

// lowFuel reports whether s should refuel before its next survey.
func (w *World) lowFuel(s *Ship) bool {
	cargo := w.carried(s)
	return s.Stats.DeltaV(s.Propellant, cargo) < refuelDeltaV*s.Stats.DeltaV(s.Stats.Propellant, cargo)
}

// restockColony returns the unblockaded player colony in s's system that is
// nearest to s, or nil.
func (w *World) restockColony(s *Ship) *Colony {
	sx, sy := w.ShipPosition(s, w.Time)
	var best *Colony
	bestD := math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Blockaded || w.UnderWay(c) || w.SystemOf(c.Body) != w.SystemOf(s.Body) {
			continue
		}
		x, y := w.BodyPosition(c.Body, w.Time)
		if d := math.Hypot(x-sx, y-sy); d < bestD {
			best, bestD = c, d
		}
	}
	return best
}

// surveyBase returns the unblockaded player colony nearest to s, in any
// system, or nil; with refinery true, the nearest that has a fuel refinery.
// restockColony is the same search limited to s's system.
func (w *World) surveyBase(s *Ship, refinery bool) *Colony {
	p := w.ShipPlace(s, w.Time)
	var best *Colony
	bestD := math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Blockaded || w.UnderWay(c) || refinery && !c.Has(Refinery) {
			continue
		}
		if d := distance(p, w.bodyPlace(c.Body, w.Time)); d < bestD {
			best, bestD = c, d
		}
	}
	return best
}

// tripFrom plans s's sublight trip from body from at time t0 to body to,
// with the propellant and load s has now.
func (w *World) tripFrom(s *Ship, from BodyID, t0 Time, to BodyID) (Trip, error) {
	frame := w.commonFrame(from, to)
	x, y := w.BodyPosition(from, t0)
	fx, fy := w.framePos(frame, t0)
	a, dv := w.drive(s)
	tr, _, err := w.sublight(s, x-fx, y-fy, t0, to, frame, a, dv)
	return tr, err
}

// canSurvey reports whether s can fly to target, survey it and fly on to
// home before its crew runs out of supplies. Ships that use none, without crew
// or with enough waste recycling, only need to reach target.
func (w *World) canSurvey(s *Ship, target BodyID, home *Colony) bool {
	t := *s
	t.Crew = 0 // supplies are checked here, for the whole round trip
	out, dv, err := w.PlanTrip(&t, target)
	if err != nil || s.Eaters() == 0 {
		return err == nil && out.Arrive-out.Depart <= maxUncrewedSurvey
	}
	t.Propellant -= w.tripBurn(&t, &out, dv) // what is left for the way back
	if home == nil {
		return false
	}
	work := 0.0
	if !w.Surveyed(target) {
		work += OrbitalSurveyWork
	}
	if sv := w.SurveyOf(target); sv.Level < LandedSurvey && (sv.Life == LifeAnomaly || sv.Life == LifeProbable) && landable(&w.Bodies[target]) {
		work += LandedSurveyWork
	}
	end := out.Arrive + Time(math.Ceil(work/w.SurveyRate(s)))*Day
	if target != home.Body {
		back, err := w.tripFrom(&t, target, end, home.Body)
		if err != nil {
			return false
		}
		end = back.Arrive
	}
	return s.lasts(end - w.Time)
}

// canSurveyFTL reports whether s can fly by FTL to target in another
// system, survey it and fly back to base. The return leg departs after
// the survey work, on the propellant and warp fuel the outbound leg leaves:
// what fuel scoops could take abroad does not count. A ship that uses
// no supplies must be able to get back too, not just reach the target, and takes no
// outbound trip longer than maxUncrewedSurvey.
func (w *World) canSurveyFTL(s *Ship, target BodyID, base *Colony) bool {
	t := *s
	t.Crew = 0 // supplies are checked here, for the whole round trip
	out, dv, err := w.PlanTrip(&t, target)
	if err != nil {
		return false
	}
	t.Propellant -= w.tripBurn(&t, &out, dv)
	if s.Eaters() == 0 && out.Arrive-out.Depart > maxUncrewedSurvey {
		return false
	}
	if out.FTL != nil {
		t.WarpFuel -= out.FTL.Fuel // what the outbound leg leaves
	}
	t.Body, t.Trip = target, nil
	work := 0.0
	if !w.Surveyed(target) {
		work += OrbitalSurveyWork
	}
	if sv := w.SurveyOf(target); sv.Level < LandedSurvey && (sv.Life == LifeAnomaly || sv.Life == LifeProbable) && landable(&w.Bodies[target]) {
		work += LandedSurveyWork
	}
	end := out.Arrive + Time(math.Ceil(work/w.SurveyRate(s)))*Day
	if target != base.Body {
		back, err := w.planReturnFTL(&t, target, end, base)
		if err != nil {
			return false
		}
		end = back.Arrive
	}
	return s.lasts(end - w.Time)
}

// planReturnFTL plans s's FTL trip from target to base.Body, departing at
// t0, with the propellant and warp fuel s has on the copy passed in.
func (w *World) planReturnFTL(t *Ship, target BodyID, t0 Time, base *Colony) (Trip, error) {
	cargo, st := w.carried(t), w.DriveStats(&t.Stats)
	tr, _, err := w.planFTL(t, w.bodyPlace(target, t0), base.Body,
		st.Acceleration(t.Propellant, cargo), tripDeltaVShare*st.DeltaV(t.Propellant, cargo), t0)
	return tr, err
}

// nearestFTLTarget returns the first unsurveyed, unclaimed, non-star body
// in a detected system other than s's that s can survey and get back from
// (see canSurveyFTL) with heliumReserve to spare, nearest system first. An
// ungenerated system is generated only after cheap warp-fuel, supplies and
// warp-time checks have passed,
// so automation does not generate the galaxy just to look at it.
//
// ftl remembers canSurveyFTL answers within one day's automation: idle
// survey ships of one class wait together at the base, and each would
// otherwise plan the same failing trips to every body in reach.
func (w *World) nearestFTLTarget(s *Ship, claimed map[BodyID]bool, base *Colony, ftl map[ftlKey]bool) (BodyID, bool) {
	spare := *s
	spare.WarpFuel -= w.heliumReserve(s, base)
	s = &spare
	here := w.SystemOf(s.Body)
	p := w.ShipPlace(s, w.Time)
	a, dv := w.drive(s)
	var ids []SystemID
	for i := range w.Systems {
		if w.Systems[i].Detected && w.Systems[i].ID != here {
			ids = append(ids, w.Systems[i].ID)
		}
	}
	slices.SortFunc(ids, func(a, b SystemID) int {
		return cmp.Compare(w.SystemDistance(here, a), w.SystemDistance(here, b))
	})
	for _, id := range ids {
		d := w.SystemDistance(here, id)
		// Both legs need an engage and the warp itself.
		if s.WarpFuel < 2*warpEngageFuel+2*d*warpFuelPerLy {
			continue
		}
		// Warp alone takes this long each way; supplies must cover it
		// (with the margin) before sublight legs and survey time count.
		if !s.lasts(2 * Time(math.Ceil(d/s.Stats.WarpSpeed)) * Day) {
			continue
		}
		// Without use of supplies, the outbound leg may not exceed maxUncrewedSurvey,
		// and flying to the warp limit and the warp itself take this long.
		// Checked here so that systems out of reach are skipped without
		// planning a trip to each of their bodies.
		if s.Eaters() == 0 && d > 0 {
			x, y := w.GalaxyPosition(id)
			out, _ := w.leaveSystem(p, (x-p.GX)/d, (y-p.GY)/d, a, dv, w.Time)
			if out.Arrive-w.Time+Time(math.Ceil(d/s.Stats.WarpSpeed*float64(Day))) > maxUncrewedSurvey {
				continue
			}
		}
		if !w.Systems[id].Generated {
			if err := w.EnsureSystem(id); err != nil {
				continue
			}
		}
		sys := &w.Systems[id]
		for b := sys.FirstBody; b < sys.FirstBody+BodyID(sys.NumBodies); b++ {
			if w.Bodies[b].Kind == KindStar || w.surveyDone(b) || claimed[b] {
				continue
			}
			if w.canSurveyFTLMemo(s, b, base, ftl) {
				return b, true
			}
		}
	}
	return NoBody, false
}

// ftlKey is what canSurveyFTL's answer depends on, for an idle ship that
// neither tows nor is towed.
type ftlKey struct {
	body, target, base             BodyID
	stats                          ClassStats
	crew, automationLost           int
	eaters                         int64
	supplies, propellant, warpFuel float64
}

// canSurveyFTLMemo is canSurveyFTL, with answers kept in ftl.
func (w *World) canSurveyFTLMemo(s *Ship, target BodyID, base *Colony, ftl map[ftlKey]bool) bool {
	if s.Towing != 0 || s.TowedBy != 0 || w.TowedHabitat(s) != nil {
		return w.canSurveyFTL(s, target, base)
	}
	k := ftlKey{s.Body, target, base.Body, s.Stats, s.Crew, s.AutomationLost, s.Eaters(), s.Supplies, s.Propellant, s.WarpFuel}
	ok, seen := ftl[k]
	if !seen {
		ok = w.canSurveyFTL(s, target, base)
		ftl[k] = ok
	}
	return ok
}

// nearestUnsurveyed returns the closest body to s that is not surveyed, not
// claimed, and that s can survey (see canSurvey).
func (w *World) nearestUnsurveyed(s *Ship, claimed map[BodyID]bool, home *Colony) (BodyID, bool) {
	sx, sy := w.ShipPosition(s, w.Time)
	best, bestD := NoBody, math.Inf(1)
	here := w.SystemOf(s.Body)
	for i := range w.Bodies {
		b := &w.Bodies[i]
		if b.System != here || b.Kind == KindStar || w.surveyDone(b.ID) || claimed[b.ID] {
			continue
		}
		x, y := w.BodyPosition(b.ID, w.Time)
		if d := math.Hypot(x-sx, y-sy); d < bestD {
			if w.canSurvey(s, b.ID, home) {
				best, bestD = b.ID, d
			}
		}
	}
	return best, best != NoBody
}

// SetSurveyMode sets the survey automation mode.
type SetSurveyMode struct{ Mode AutoMode }

func (c SetSurveyMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.SurveyAuto.Mode = c.Mode
	return nil
}

// AcceptSurveyProposals sends the trips proposed in Advised mode.
type AcceptSurveyProposals struct{}

func (AcceptSurveyProposals) apply(w *World) error {
	for _, p := range w.SurveyAuto.Proposals {
		if s := w.Ship(p.Ship); s != nil && !s.Manual && s.Trip == nil {
			_ = MoveShip{Ship: p.Ship, Target: p.Target}.apply(w)
		}
	}
	w.SurveyAuto.Proposals = nil
	return nil
}

// defenseAutomation runs daily: each idle armed ship not already in a
// fight goes to the nearest player colony in its system that has enemy
// fleets in orbit. One without such a colony, or without missiles for its only
// weapons, restocks if it has to, also with helium-3. Marines whom a captured ship
// does not need as its crew return to troop ships at the same body.
func (w *World) defenseAutomation() {
	a := &w.DefenseAuto
	a.Proposals = a.Proposals[:0]
	if a.Mode == Manual {
		return
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if a.Mode == Automatic && !s.Manual && s.Trip == nil && s.SpareMarines() > 0 && !w.hostileAt(s.Body) {
			_ = ReturnMarines{Ship: s.ID}.apply(w) // they stay if there is no room
		}
		if s.Stats.Attack == 0 || s.Manual || s.Task.Kind == TaskHaul || s.Task.Kind == TaskClone || s.Trip != nil || w.hostileAt(s.Body) || !s.Flown() {
			continue
		}
		sx, sy := w.BodyPosition(s.Body, w.Time)
		target, best := NoBody, math.Inf(1)
		for j := range w.Colonies {
			c := &w.Colonies[j]
			if !s.CanFire() || c.Owner != 0 || !c.Blockaded || w.SystemOf(c.Body) != w.SystemOf(s.Body) {
				continue
			}
			x, y := w.BodyPosition(c.Body, w.Time)
			if d := math.Hypot(x-sx, y-sy); d < best {
				target, best = c.Body, d
			}
		}
		if target == NoBody {
			if w.Bombarding(s) == nil && !w.returnToContact(s, a) && !w.restockMissiles(s, a) {
				w.topUp(s, a)
			}
			continue
		}
		if a.Mode == Advised {
			a.propose(s, ShipProposal{Ship: s.ID, Target: target})
			continue
		}
		if err := (MoveShip{Ship: s.ID, Target: target}).apply(w); err == nil {
			w.shipEvent(s, EventWarNews, -1, true, "%s leaves to defend %s", s.Name, w.Bodies[target].Name)
		}
	}
}

// SetDefenseMode sets the defense automation mode.
type SetDefenseMode struct{ Mode AutoMode }

func (c SetDefenseMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.DefenseAuto.Mode = c.Mode
	return nil
}

// AcceptDefenseProposals sends the trips proposed in Advised mode.
type AcceptDefenseProposals struct{}

func (AcceptDefenseProposals) apply(w *World) error {
	for _, p := range w.DefenseAuto.Proposals {
		if s := w.Ship(p.Ship); s != nil && !s.Manual && s.Trip == nil {
			_ = MoveShip{Ship: p.Ship, Target: p.Target}.apply(w)
		}
	}
	w.DefenseAuto.Proposals = nil
	return nil
}
