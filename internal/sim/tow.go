package sim

import (
	"fmt"
	"math"
)

// Towing, scrapping and scuttling. See docs/design/ships.md#towing-scrapping-and-scuttling.

// scrapReturn is the share of a ship's industry points that scrapping returns.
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

// TowedHabitat returns the habitat s tows, or nil.
func (w *World) TowedHabitat(s *Ship) *Colony {
	if !s.Stats.Tow {
		return nil
	}
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.TowedBy == s.ID {
			return c
		}
	}
	return nil
}

// HabitatTug returns the ship that has habitat c in tow, or nil.
func (w *World) HabitatTug(c *Colony) *Ship {
	if c.TowedBy == 0 {
		return nil
	}
	return w.Ship(c.TowedBy)
}

// UnderWay reports whether c is a habitat that a tug is moving now. Its Body
// is then the star of the system, and no ship can reach it.
func (w *World) UnderWay(c *Colony) bool {
	s := w.HabitatTug(c)
	return s != nil && s.Trip != nil
}

// tows reports whether s has a ship or a habitat in tow.
func (w *World) tows(s *Ship) bool { return w.Towed(s) != nil || w.TowedHabitat(s) != nil }

// CanTowHabitat reports why tug cannot take habitat c in tow now, or nil.
func (w *World) CanTowHabitat(tug *Ship, c *Colony) error {
	switch {
	case !tug.Stats.Tow:
		return fmt.Errorf("%s has no tug module", tug.Name)
	case c.Owner != 0 || c.Type == Surface:
		return fmt.Errorf("%s is no habitat of ours", c.Name)
	case tug.Trip != nil || tug.Body != c.Body || w.UnderWay(c):
		return fmt.Errorf("%s is not at %s", tug.Name, c.Name)
	case w.tows(tug) || w.Tug(tug) != nil:
		return fmt.Errorf("%s is already in a tow", tug.Name)
	case tug.Asteroid != 0:
		return fmt.Errorf("%s pushes an asteroid", tug.Name)
	case w.HabitatTug(c) != nil:
		return fmt.Errorf("%s is already in a tow", c.Name)
	}
	return nil
}

// TowHabitat has Tug take habitat Colony in tow. The tug's next trip, within
// the system, moves it; it lets go on arrival.
type TowHabitat struct {
	Tug    ShipID
	Colony ColonyID
}

func (c TowHabitat) apply(w *World) error {
	tug := w.Ship(c.Tug)
	if tug == nil {
		return fmt.Errorf("no ship %d", c.Tug)
	}
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if err := w.CanTowHabitat(tug, col); err != nil {
		return err
	}
	col.TowedBy = tug.ID
	return nil
}

// departHabitat has the habitat that s tows, if any, leave its world with s.
func (w *World) departHabitat(s *Ship) {
	c := w.TowedHabitat(s)
	if c == nil || w.Adrift(c) {
		return
	}
	c.WorldShare, c.Share = c.Share, allLife
	for w.Bodies[c.Body].Parent != NoBody {
		c.Body = w.Bodies[c.Body].Parent
	}
}

// arriveHabitat leaves the habitat that s tows, if any, at the body s has
// just reached and names it after that. Its people go back to the jobs they
// had.
func (w *World) arriveHabitat(s *Ship) {
	c := w.TowedHabitat(s)
	if c == nil {
		return
	}
	was := w.Adrift(c)
	c.Body, c.TowedBy = s.Body, 0
	if was && !w.Adrift(c) {
		if c.Share = c.WorldShare; c.Share == [NumJobs]float64{} { // built in open space
			c.Share = w.AutoTarget(c)
			c.Target = c.Share
		}
	}
	old := c.Name
	c.Name = w.habitatName(c.Body)
	w.event(EventShipArrived, c.ID, false, "%s brought %s to %s; it is now called %s", s.Name, old, w.Bodies[c.Body].Name, c.Name)
}

// carried returns the mass s carries besides its own dry mass and
// propellant (kg): its cargo, and the whole ship or habitat it tows.
func (w *World) carried(s *Ship) float64 {
	if c := w.TowedHabitat(s); c != nil {
		return s.Cargo*tonne + Habitats[c.Type].Mass
	}
	if t := w.Towed(s); t != nil {
		return (s.Cargo+t.Cargo)*tonne + t.Stats.DryMass + t.Propellant
	}
	return s.Cargo * tonne
}

// CanTow reports whether tug can take target in tow now.
func (w *World) CanTow(tug, target *Ship) error {
	switch {
	case !tug.Stats.Tow:
		return fmt.Errorf("%s has no tug module", tug.Name)
	case tug.ID == target.ID:
		return fmt.Errorf("a ship cannot tow itself")
	case tug.Trip != nil || target.Trip != nil || tug.Body != target.Body:
		return fmt.Errorf("%s and %s are not in orbit of the same body", tug.Name, target.Name)
	case w.tows(tug) || w.Tug(tug) != nil:
		return fmt.Errorf("%s is already in a tow", tug.Name)
	case tug.Asteroid != 0 || target.Asteroid != 0:
		return fmt.Errorf("one of them pushes an asteroid")
	case w.tows(target) || w.Tug(target) != nil:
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

// ReleaseTow lets go of the ship or habitat Tug tows. Both must be in orbit.
type ReleaseTow struct {
	Tug ShipID
}

func (c ReleaseTow) apply(w *World) error {
	tug := w.Ship(c.Tug)
	if tug == nil {
		return fmt.Errorf("no ship %d", c.Tug)
	}
	if !w.tows(tug) {
		return fmt.Errorf("%s tows nothing", tug.Name)
	}
	if tug.Trip != nil {
		return fmt.Errorf("%s cannot let go in flight", tug.Name)
	}
	if c := w.TowedHabitat(tug); c != nil {
		c.TowedBy = 0
		return nil
	}
	w.Towed(tug).TowedBy = 0
	tug.Towing = 0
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
		if col.Owner != 0 || !col.Has(Shipyard) || w.UnderWay(col) {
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
	return w.ownAt(b, func(c *Colony) bool { return c.Has(Shipyard) })
}

// scrap takes s apart at the shipyard it orbits: half its points go to the
// project at the front of the queue, and its people join the colony, or one of
// their species there. An army
// that has no room there goes home as reservists, and one of robots is scrapped.
func (w *World) scrap(s *Ship) {
	c := w.scrapyard(s.Body)
	c.credit(scrapReturn * s.Stats.Points)
	join := func(n int64, id PolityID) {
		to := w.ownAt(s.Body, func(o *Colony) bool { return o.Species == id && !o.Outpost && o.Population() > 0 })
		if to == nil {
			to = c
		}
		w.settle(to, n, id)
	}
	join(int64(s.Crew), s.Species)
	join(s.Colonists, s.Settlers)
	for u := range numUnits {
		if !u.army() || c.Type.TakesArmies() {
			c.force(u).add(s.force(u).people())
		}
	}
	if !c.Type.TakesArmies() {
		c.comeHome(s.Army)
		c.ArmyReserve += s.Army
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

// ScuttleShip destroys a ship where it is, with everything and everyone
// aboard. Nothing is salvaged.
type ScuttleShip struct {
	Ship ShipID
}

func (c ScuttleShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	people := s.People()
	w.outrage(ScuttleAnger(people))
	if people > 0 {
		w.event(EventShipArrived, -1, false, "%s was scuttled with %d aboard", s.Name, people)
	} else {
		w.event(EventShipArrived, -1, false, "%s was scuttled", s.Name)
	}
	w.dropShip(s)
	return nil
}

// People returns how many people are aboard: crew, colonists or passengers, and
// troops, but no robots.
func (s *Ship) People() int64 { return int64(s.Crew) + s.Colonists + int64(s.troops()) }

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
			w.shipEvent(s, EventOrderFailed, -1, false, "%s found no shipyard to be scrapped at", s.Name)
		}
	}
}
