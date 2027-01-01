package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// ColonizeMode is where a ship with a colony module founds a colony by itself
// (human).
type ColonizeMode uint8

const (
	ColonizeNever    ColonizeMode = iota
	ColonizeSystem                // in the system it is in
	ColonizeAnywhere              // wherever it can get to

	numColonizeModes
)

// SetColonize sets where a colony ship founds a colony by itself.
type SetColonize struct {
	Ship ShipID
	Mode ColonizeMode
}

func (c SetColonize) apply(w *World) error {
	s := w.Ship(c.Ship)
	switch {
	case s == nil:
		return fmt.Errorf("no ship %d", c.Ship)
	case c.Mode >= numColonizeModes:
		return fmt.Errorf("unknown colonization mode %d", c.Mode)
	case s.Stats.Colonists == 0:
		return fmt.Errorf("%s has no colony module", s.Name)
	}
	s.Colonize, s.NextSearch = c.Mode, 0
	return nil
}

// colonization runs daily: each idle automatic colony ship of mode mode goes to
// found a colony on the most habitable world it can, with or without colonists
// aboard (human). Its own automation acts, so it needs no contact.
func (w *World) colonization(mode ColonizeMode) {
	auto := ShipAutomation{Mode: Automatic}
	var ids []ShipID // founding a colony removes the ship
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Colonize == mode && s.Stats.Colonists > 0 && !s.Manual && s.Trip == nil && s.Task.Kind == TaskNone && s.Flown() && len(s.Queue) == 0 &&
			s.Soldiers() == 0 && s.Asteroid == 0 && !w.tows(s) && w.Tug(s) == nil && (mode == ColonizeSystem || w.Time >= s.NextSearch) {
			ids = append(ids, s.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	lasers := w.enemyLasers()
	for _, id := range ids {
		s := w.Ship(id)
		switch b := w.newWorld(s, lasers); b {
		case NoBody:
			s.NextSearch = w.Time + ftlSearchDays*Day // planning trips to every world is slow
		case s.Body:
			_ = FoundColony{Ship: id}.apply(w) // newWorld has checked it
		default:
			if w.send(s, b, &auto, "to colonize"); s.Trip != nil {
				s.Task = Task{Kind: TaskColonize}
			}
		}
	}
}

// newWorld returns the most habitable world for the species aboard s that it can
// found a colony on and reach with supplies for the whole trip, or NoBody. Of
// worlds without habitability, those that an atmospheric processor could improve
// come first (human); of equals the nearest does. It knows only systems that were
// visited. It passes over worlds that another ship is on its way to colonize for
// the same species, that enemies guard, and where a civilization is known to live,
// or found by the ship in orbit: to settle among those is up to the player.
func (w *World) newWorld(s *Ship, lasers map[BodyID]bool) BodyID {
	here, id := w.SystemOf(s.Body), s.Founders()
	taken := map[BodyID]bool{}
	for i := range w.Ships {
		if o := &w.Ships[i]; o.Trip != nil && o.Task.Kind == TaskColonize && o.Founders() == id {
			taken[o.Trip.Target] = true
		}
	}
	type site struct {
		body BodyID
		hab  int     // for the species aboard, 0 to 100, or -1 if no processor could ever raise it above 0
		ly   float64 // to its system
		d    float64 // m, within the system
	}
	var sites []site
	sx, sy := w.BodyPosition(s.Body, w.Time)
	reach := map[SystemID]float64{here: 0} // ly, or infinite if s cannot get there
	linked := len(w.CutOff(s)) > 0         // its relay has to stay
	for i := range w.Bodies {
		b := &w.Bodies[i]
		ly, ok := reach[b.System]
		if !ok {
			ly = math.Inf(1)
			if d := w.SystemDistance(here, b.System); s.Colonize == ColonizeAnywhere && !linked && s.Stats.WarpSpeed > 0 && w.Systems[b.System].Visited &&
				s.WarpFuel >= warpEngageFuel+d*warpFuelPerLy && (s.Eaters() == 0 || d/s.Stats.WarpSpeed <= s.SupplyDays()) {
				ly = d
			}
			reach[b.System] = ly
		}
		if math.IsInf(ly, 1) || taken[b.ID] || lasers[b.ID] || w.CanColonize(s, b.ID) != nil || w.hostileAt(b.ID) {
			continue
		}
		if n := w.strangers(b.ID); n != nil && (b.ID == s.Body || w.polity(n.Owner).Contact != NoContact) {
			continue
		}
		x, y := w.BodyPosition(b.ID, w.Time)
		at := site{body: b.ID, hab: b.Habitability, ly: ly}
		if id != 0 {
			at.hab = w.HabitabilityFor(id, b)
		}
		if at.hab == 0 && !w.improvable(b.ID, w.speciesNeeds(id)) {
			at.hab = -1
		}
		if ly == 0 {
			at.d = math.Hypot(x-sx, y-sy)
		}
		sites = append(sites, at)
	}
	slices.SortStableFunc(sites, func(a, b site) int {
		return cmp.Or(cmp.Compare(b.hab, a.hab), cmp.Compare(a.ly, b.ly), cmp.Compare(a.d, b.d))
	})
	for _, at := range sites {
		if at.body == s.Body || w.reachesFed(s, at.body) {
			return at.body
		}
	}
	return NoBody
}
