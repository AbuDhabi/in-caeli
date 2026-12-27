package sim

import (
	"fmt"
	"slices"
)

// FoundColony uses a ship in orbit to found a colony on the surface of its
// body; other places take habitats. Only a ship with a colony module can
// (decision, human). Its colonists and crew settle there; a ship without
// colonists leaves its crew, and an automated ship without colonists founds an
// empty colony that people can join later. The colony module leaves an
// entanglement relay (human), and the ship is used up.
type FoundColony struct {
	Ship ShipID
}

func (c FoundColony) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if s.Trip != nil {
		return fmt.Errorf("%s is travelling", s.Name)
	}
	if err := w.CanColonize(s, s.Body); err != nil {
		return err
	}
	if err := w.sharesNot(s.Body); err != nil {
		return err
	}
	if n := w.NativeColony(s.Body); n != nil && n.Owner != 0 {
		w.meet(w.polity(n.Owner), "our colonists settled on their world")
	}
	body := &w.Bodies[s.Body]
	people := s.Colonists + int64(s.Crew) // the crew stays: the ship is used up
	col := Colony{
		ID: ColonyID(len(w.Colonies)), Name: body.Name, Body: s.Body, Type: Surface,
		Construction:   Automatic,
		Faction:        w.Ruling(),
		Milestone:      milestoneBelow(people),
		Infrastructure: infraMargin * float64(s.Stats.PeopleCapacity()+int64(s.Stats.Crew)),
	}
	if people > 0 {
		col.Pops = []Pop{{Species: "human", Size: people}}
	} else {
		col.Stability = 100 // empty: no one to grow discontent
	}
	col.Facilities[Relay] = true // part of the colony module
	w.startJobs(&col)
	if people > 0 {
		col.Stability = w.StabilityTarget(&col)
	}
	col.Loyalty = w.LoyaltyTarget(&col)
	w.Colonies = append(w.Colonies, col)
	if int(col.Body) < len(w.Surveys) && w.Surveys[col.Body].Level < LandedSurvey {
		w.Surveys[col.Body].Level = LandedSurvey // the colonists see for themselves
		w.updateLife(col.Body)
	}
	w.removeShip(s.ID)
	if people == 0 {
		w.event(EventColonyFounded, col.ID, false, "Founded an empty colony on %s", body.Name)
	} else {
		w.event(EventColonyFounded, col.ID, false, "Founded a colony on %s, with %s",
			body.Name, formatPeople(people))
	}
	return nil
}

// CanColonize reports why ship s cannot found a colony on body b, or nil. It
// tells no more than the player knows.
func (w *World) CanColonize(s *Ship, b BodyID) error {
	if b < 0 || int(b) >= len(w.Bodies) {
		return fmt.Errorf("no body %d", b)
	}
	if s.Stats.Colonists == 0 {
		return fmt.Errorf("%s has no colony module", s.Name)
	}
	if !w.Bodies[b].Kind.IsSolid() {
		return fmt.Errorf("%s has no solid surface: only habitats can be built there", w.Bodies[b].Name)
	}
	if w.SurfaceColony(b) != nil {
		return fmt.Errorf("%s already has a colony", w.Bodies[b].Name)
	}
	if n := w.NativeColony(b); n != nil && n.Owner != 0 && w.polity(n.Owner).Contact != NoContact {
		return w.sharesNot(b)
	}
	return nil
}

// Colonize sends a ship to body Target, where it founds a colony as soon as
// it arrives. A ship already on its way there keeps its course. NoBody calls
// that off: the ship flies on and waits in orbit.
type Colonize struct {
	Ship   ShipID
	Target BodyID
}

func (c Colonize) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if c.Target == NoBody {
		if s.Task.Kind == TaskColonize {
			s.Task = Task{}
		}
		return nil
	}
	if err := w.CanColonize(s, c.Target); err != nil {
		return err
	}
	if s.TripTarget() != c.Target || s.Trip != nil && s.Trip.Drift {
		if err := (MoveShip{Ship: c.Ship, Target: c.Target}).apply(w); err != nil {
			return err
		}
	}
	if s.Trip == nil {
		return FoundColony{Ship: c.Ship}.apply(w)
	}
	s.Task = Task{Kind: TaskColonize}
	return nil
}

// colonizeArrived has ships that were sent to colonize a body found their
// colony there. If one of ours was founded meanwhile, the people join it as
// far as it has room. It runs every tick after moveShips.
func (w *World) colonizeArrived() {
	var ids []ShipID
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Task.Kind == TaskColonize && s.Trip == nil {
			ids = append(ids, s.ID)
		}
	}
	for _, id := range ids {
		s := w.Ship(id)
		s.Task = Task{}
		err := FoundColony{Ship: id}.apply(w)
		if err == nil {
			continue
		}
		if c := w.SurfaceColony(s.Body); c != nil && (Settle{Ship: id, Colony: c.ID}).apply(w) == nil {
			continue
		}
		w.shipEvent(s, EventOrderFailed, -1, false, "%s founded no colony: %v", s.Name, err)
	}
}

// removeShip deletes ship id.
func (w *World) removeShip(id ShipID) {
	w.Ships = slices.DeleteFunc(w.Ships, func(s Ship) bool { return s.ID == id })
}

// Settle moves the colonists of a ship in orbit into player colony Colony at
// the same body. Unlike FoundColony, the ship is not used up: it can go back for
// more colonists.
type Settle struct {
	Ship   ShipID
	Colony ColonyID
}

func (c Settle) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col, err := w.docked(s, c.Colony)
	if err != nil {
		return err
	}
	if err := w.humansOnly(col); err != nil {
		return err
	}
	n := s.Colonists
	if n == 0 {
		return fmt.Errorf("%s carries no colonists", s.Name)
	}
	if float64(col.Population()+n) > col.capacity(w) {
		return fmt.Errorf("%s has no room for %s more", col.Name, formatPeople(n))
	}
	col.addPeople(n)
	s.Colonists = 0
	w.event(EventColonyFounded, col.ID, false, "%s: %s brought %s colonists", col.Name, s.Name, formatPeople(n))
	return nil
}

// docked returns colony id if it is the player's and s is at its body.
func (w *World) docked(s *Ship, id ColonyID) (*Colony, error) {
	col, err := w.colony(id)
	if err != nil {
		return nil, err
	}
	if s.Trip != nil || s.Body != col.Body || w.UnderWay(col) {
		return nil, fmt.Errorf("%s is not at %s", s.Name, col.Name)
	}
	return col, nil
}

// addPeople adds n people who come from elsewhere to colony c. Humans who end up
// in a colony of another species, such as a crew, are too few to matter there.
func (c *Colony) addPeople(n int64) {
	if n > 0 {
		there := float64(c.Population())
		c.Natives *= there / (there + float64(n))
	}
	for i := range c.Pops {
		if c.Pops[i].Species == "human" || c.Species != 0 {
			c.Pops[i].Size += n
			return
		}
	}
	c.Pops = append(c.Pops, Pop{Species: "human", Size: n})
}

// LoadColonists fills a ship's colony or passenger modules with
// people from player colony Colony at the same body. It takes at most half
// the colony's people.
type LoadColonists struct {
	Ship   ShipID
	Colony ColonyID
}

func (c LoadColonists) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col, err := w.docked(s, c.Colony)
	if err != nil {
		return err
	}
	if err := w.humansOnly(col); err != nil {
		return err
	}
	room := s.Stats.PeopleCapacity() - s.Colonists
	if room <= 0 {
		return fmt.Errorf("%s has no room for colonists", s.Name)
	}
	if col.Population() < 2*room {
		return fmt.Errorf("%s has too few people to spare %s", col.Name, formatPeople(room))
	}
	s.Colonists += col.takePeople(room)
	return nil
}
