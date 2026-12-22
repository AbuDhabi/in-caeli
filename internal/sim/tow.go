package sim

import (
	"fmt"
	"math"
)

// Towing, scrapping and scuttling. See docs/design/ships.md#towing-scrapping-and-scuttling.

// scrapReturn is the share of a ship's build cost that scrapping returns.
const scrapReturn = 0.5

// Towed returns the ship s tows, or nil. Links are checked both ways, so a
// link to a ship that is gone or towed by another counts as no tow.
func (w *World) Towed(s *Ship) *Ship {
	if s.Towing == 0 {
		return nil
	}
	if t := w.Ship(s.Towing); t != nil && t.TowedBy == s.ID {
		return t
	}
	return nil
}

// Tug returns the ship towing s, or nil.
func (w *World) Tug(s *Ship) *Ship {
	if s.TowedBy == 0 {
		return nil
	}
	if t := w.Ship(s.TowedBy); t != nil && t.Towing == s.ID {
		return t
	}
	return nil
}

// carried returns the mass s carries besides its own dry mass and
// propellant (kg): its cargo and the whole ship it tows.
func (w *World) carried(s *Ship) float64 {
	m := s.Load() * tonne
	if t := w.Towed(s); t != nil {
		m += t.Stats.DryMass + t.Propellant + t.Load()*tonne
	}
	return m
}

// CanTow reports whether tug can take target in tow now.
func (w *World) CanTow(tug, target *Ship) error {
	switch {
	case !tug.Stats.Tow:
		return fmt.Errorf("%s has no tow rig", tug.Name)
	case tug.ID == target.ID:
		return fmt.Errorf("a ship cannot tow itself")
	case tug.Trip != nil || target.Trip != nil || tug.Body != target.Body:
		return fmt.Errorf("%s and %s are not in orbit of the same body", tug.Name, target.Name)
	case w.Towed(tug) != nil || w.Tug(tug) != nil:
		return fmt.Errorf("%s is already in a tow", tug.Name)
	case tug.Asteroid.Total() > 0 || target.Asteroid.Total() > 0:
		return fmt.Errorf("one of them pushes an asteroid")
	case w.Towed(target) != nil || w.Tug(target) != nil:
		return fmt.Errorf("%s is already in a tow", target.Name)
	}
	return nil
}

// TowShip has Tug take Target in tow. They fly together until released;
// the tug's drive moves both.
type TowShip struct {
	Tug    ShipID
	Target ShipID
}

func (c TowShip) apply(w *World) error {
	tug, target := w.Ship(c.Tug), w.Ship(c.Target)
	if tug == nil || target == nil {
		return fmt.Errorf("no such ship")
	}
	if err := w.CanTow(tug, target); err != nil {
		return err
	}
	tug.Towing, target.TowedBy = target.ID, tug.ID
	return nil
}

// ReleaseTow lets go of the ship Tug tows. Both must be in orbit.
type ReleaseTow struct {
	Tug ShipID
}

func (c ReleaseTow) apply(w *World) error {
	tug := w.Ship(c.Tug)
	if tug == nil {
		return fmt.Errorf("no ship %d", c.Tug)
	}
	t := w.Towed(tug)
	if t == nil {
		return fmt.Errorf("%s tows nothing", tug.Name)
	}
	if tug.Trip != nil {
		return fmt.Errorf("%s cannot let go in flight", tug.Name)
	}
	tug.Towing, t.TowedBy = 0, 0
	return nil
}

// ScrapShip sends a ship to the nearest own colony with a shipyard that it
// can reach and scraps it there, or at once if it is at one.
type ScrapShip struct {
	Ship ShipID
}

func (c ScrapShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if s.Trip == nil && w.scrapyard(s.Body) != nil {
		w.scrap(s)
		return nil
	}
	if w.Tug(s) != nil {
		return fmt.Errorf("%s is in tow; have the tug bring it to a shipyard", s.Name)
	}
	var best *Colony
	arrive := Time(math.MaxInt64)
	for i := range w.Colonies {
		col := &w.Colonies[i]
		if col.Owner != 0 || col.Count(Shipyard, 0) == 0 {
			continue
		}
		if tr, _, err := w.PlanTrip(s, col.Body); err == nil && tr.Arrive < arrive {
			best, arrive = col, tr.Arrive
		}
	}
	if best == nil {
		return fmt.Errorf("%s cannot reach a shipyard", s.Name)
	}
	if err := (MoveShip{Ship: s.ID, Target: best.Body}).apply(w); err != nil {
		return err
	}
	s.Task = Task{Kind: TaskScrap, Colony: best.ID}
	return nil
}

// scrapyard returns the own colony with a shipyard on body b, or nil.
func (w *World) scrapyard(b BodyID) *Colony {
	if c := w.ColonyAt(b); c != nil && c.Owner == 0 && c.Count(Shipyard, 0) > 0 {
		return c
	}
	return nil
}

// scrap takes s apart at the shipyard it orbits: half its build cost, its
// cargo and fuel go to the colony's stock, and its people join the colony.
func (w *World) scrap(s *Ship) {
	c := w.scrapyard(s.Body)
	for r, t := range s.Stats.Cost {
		c.Stock.Add(Resource(r), scrapReturn*t)
	}
	for r, t := range s.Cargo {
		c.Stock.Add(Resource(r), t)
	}
	unloadKits(s, c)
	c.Stock.Add(Propellant, s.Propellant/tonne)
	c.Stock.Add(Helium3, s.WarpFuel)
	if len(c.Pops) > 0 {
		c.Pops[0].Size += int64(s.Crew) + s.Colonists
	}
	w.event(EventShipArrived, c.ID, false, "%s was scrapped at %s", s.Name, c.Name)
	w.dropShip(s)
}

// dropShip removes s and lets go of any tow it is in.
func (w *World) dropShip(s *Ship) {
	if t := w.Towed(s); t != nil {
		t.TowedBy = 0
	}
	if t := w.Tug(s); t != nil {
		t.Towing = 0
	}
	w.removeShip(s.ID)
}

// Scuttling destroys a ship where it is. Nothing is salvaged. Killing the
// people aboard angers labor and the military.
const (
	scuttlePerLoyalty = 10 // people aboard per point of loyalty lost
	scuttleMinAnger   = 2  // loyalty lost, at least, if anyone was aboard
	scuttleMaxAnger   = 20 // loyalty lost, at most
)

// ScuttleAnger returns the loyalty labor and the military each lose when a
// ship with people aboard (crew and colonists) is scuttled.
func ScuttleAnger(people int64) float64 {
	if people <= 0 {
		return 0
	}
	return min(max(float64(people)/scuttlePerLoyalty, scuttleMinAnger), scuttleMaxAnger)
}

// ScuttleShip destroys a ship with everything and everyone aboard.
type ScuttleShip struct {
	Ship ShipID
}

func (c ScuttleShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	people := int64(s.Crew) + s.Colonists
	if d := ScuttleAnger(people); d > 0 && w.Politics.Active() {
		w.Politics.Factions[Labor].loseLoyalty(d)
		w.Politics.Factions[MilitaryFaction].loseLoyalty(d)
	}
	if people > 0 {
		w.event(EventShipArrived, -1, false, "%s was scuttled with %d aboard", s.Name, people)
	} else {
		w.event(EventShipArrived, -1, false, "%s was scuttled", s.Name)
	}
	w.dropShip(s)
	return nil
}

// scrapArrived scraps ships on a scrap task that reached their shipyard.
// It runs every tick after moveShips.
func (w *World) scrapArrived() {
	var ids []ShipID
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Task.Kind == TaskScrap && s.Trip == nil {
			ids = append(ids, s.ID)
		}
	}
	for _, id := range ids {
		s := w.Ship(id)
		if w.scrapyard(s.Body) != nil {
			w.scrap(s)
		} else {
			s.Task = Task{}
			w.event(EventOrderFailed, -1, false, "%s found no shipyard to be scrapped at", s.Name)
		}
	}
}
