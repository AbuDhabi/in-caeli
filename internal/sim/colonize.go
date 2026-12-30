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
// entanglement relay (human), and the ship is used up. A terraformer deployed
// there before becomes part of the colony (human). Each species has its own
// colony on a world.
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
	w.land(s.Body, "our colonists settled on their world")
	body := &w.Bodies[s.Body]
	col := Colony{ID: ColonyID(len(w.Colonies)), Name: body.Name, Body: s.Body, Type: Surface, Construction: Automatic}
	old := w.outpost(s.Body) // a deployed terraformer, or nil
	stranded := int64(0)
	if old != nil {
		stranded = old.Population()
		col = *old
		col.Outpost, col.Silent, col.Pops = false, nil, slices.Clone(old.Pops)
	}
	if people := s.Colonists + int64(s.Crew); people > 0 { // the crew stays: the ship is used up
		w.adopt(&col, s.Founders())
		col.addPeople(people + stranded - col.Population())
	}
	people := col.Population()
	col.Faction = w.Ruling()
	col.Milestone = milestoneBelow(people)
	col.Infrastructure = infraMargin * float64(s.Stats.PeopleCapacity()+int64(s.Stats.Crew))
	col.Facilities[Relay] = true // part of the colony module
	col.Facilities[Processor] = col.Has(Processor) || s.Stats.Terraforms
	w.startSociety(&col)
	if old != nil {
		*old = col
	} else {
		w.Colonies = append(w.Colonies, col)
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

// startSociety sets the jobs, stability and loyalty of new colony c.
func (w *World) startSociety(c *Colony) {
	w.startJobs(c)
	c.Stability = 100 // empty: no one to grow discontent
	if c.Population() > 0 {
		c.Stability = w.StabilityTarget(c)
	}
	c.Loyalty = w.LoyaltyTarget(c)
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
	if w.surfaceOf(b, s.Founders()) != nil && w.outpost(b) == nil {
		return fmt.Errorf("%s already has a colony", w.Bodies[b].Name)
	}
	return w.knownNatives(b)
}

// outpost returns the deployed terraformer of ours on body b that no colony ship
// has reached yet, or nil.
func (w *World) outpost(b BodyID) *Colony {
	return w.ownAt(b, func(c *Colony) bool { return c.Outpost })
}

// knownNatives returns why the player cannot land anything that stays on body
// b, as far as they know who lives there, or nil.
func (w *World) knownNatives(b BodyID) error {
	if n := w.strangers(b); n != nil && w.polity(n.Owner).Contact != NoContact {
		return w.sharesNot(b)
	}
	return nil
}

// land notes what those who come to stay on body b find: the lay of the land,
// and who lives there. how tells of a first contact.
func (w *World) land(b BodyID, how string) {
	if n := w.strangers(b); n != nil {
		w.meet(w.polity(n.Owner), how)
	}
	if int(b) < len(w.Surveys) && w.Surveys[b].Level < LandedSurvey {
		w.Surveys[b].Level = LandedSurvey
		w.updateLife(b)
	}
}

// DeployTerraformer turns a ship with a terraformer module that orbits a world
// into an atmospheric processor there, with an entanglement relay if the ship
// has one (human). A colony of ours there gets them and the crew. Elsewhere the
// processor runs by itself, in a colony without infrastructure or room for
// people until a colony ship founds a proper one there; a crew is stranded
// (human).
type DeployTerraformer struct {
	Ship ShipID
}

func (c DeployTerraformer) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if s.Trip != nil {
		return fmt.Errorf("%s is travelling", s.Name)
	}
	if err := w.CanDeploy(s, s.Body); err != nil {
		return err
	}
	if err := w.sharesNot(s.Body); err != nil {
		return err
	}
	col := w.DeploySite(s.Body)
	if col == nil {
		w.land(s.Body, "our terraformer landed on their world")
		id := ColonyID(len(w.Colonies))
		w.Colonies = append(w.Colonies, Colony{ID: id, Name: w.Bodies[s.Body].Name, Body: s.Body, Type: Surface, Outpost: true,
			Construction: Automatic, Faction: w.Ruling(), Milestone: milestoneBelow(int64(s.Crew))})
		col = &w.Colonies[id]
		w.settle(col, int64(s.Crew), s.Species)
		w.startSociety(col)
		w.event(EventColonyFounded, col.ID, false, "Deployed an atmospheric processor on %s", col.Name)
	} else if col.Owner != 0 { // it left while out of contact
		return fmt.Errorf("%s is not ours any more", col.Name)
	} else {
		w.settle(col, int64(s.Crew), s.Species)
		col.Queue = slices.DeleteFunc(col.Queue, func(it BuildItem) bool { return it.Builds(Processor) || s.Stats.Relay && it.Builds(Relay) })
		w.event(EventConstructionDone, col.ID, false, "%s: %s became its atmospheric processor", col.Name, s.Name)
	}
	col.Facilities[Processor] = true
	col.Facilities[Relay] = col.Has(Relay) || s.Stats.Relay
	w.dropShip(s)
	return nil
}

// DeploySite returns the colony on the surface of body b that a terraformer
// there joins, or nil if it would be on its own: one of humans, or of another
// species in our polity.
func (w *World) DeploySite(b BodyID) *Colony {
	c := w.SurfaceColony(b)
	if c == nil {
		return w.ownAt(b, func(c *Colony) bool { return c.Type == Surface })
	}
	return c
}

// CanDeploy reports why ship s cannot deploy as an atmospheric processor on
// body b, or nil. It tells no more than the player knows.
func (w *World) CanDeploy(s *Ship, b BodyID) error {
	switch {
	case b < 0 || int(b) >= len(w.Bodies):
		return fmt.Errorf("no body %d", b)
	case !s.Stats.Terraforms:
		return fmt.Errorf("%s has no terraformer module", s.Name)
	case s.Colonists > 0 || s.Soldiers() > 0:
		return fmt.Errorf("%s has people or soldiers aboard, who have to leave it first", s.Name)
	case !w.Bodies[b].Kind.IsSolid():
		return fmt.Errorf("%s has no solid surface", w.Bodies[b].Name)
	}
	if c := w.DeploySite(b); c != nil {
		switch {
		case !c.Ours():
			return fmt.Errorf("%s has a colony that is not ours", c.Name)
		case c.Has(Processor):
			return fmt.Errorf("%s has an %v already", c.Name, Processor)
		}
		return nil
	}
	return w.knownNatives(b)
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
	n := s.Colonists
	if n == 0 {
		return fmt.Errorf("%s carries no colonists", s.Name)
	}
	if err := w.Accepts(col, s.Settlers); err != nil {
		return err
	}
	if float64(col.Population()+n) > w.roomFor(col, s.Settlers) {
		return fmt.Errorf("%s has no room for %s more", col.Name, formatPeople(n))
	}
	w.settle(col, n, s.Settlers)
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

// addPeople adds n people who come from elsewhere to colony c. Those who end up
// in a colony of another species, such as a crew, are too few to matter there.
func (c *Colony) addPeople(n int64) {
	if n <= 0 {
		return
	}
	there := float64(c.Population())
	c.Natives *= there / (there + float64(n))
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
	if s.Colonists > 0 && s.Settlers != col.Species {
		return fmt.Errorf("%s carries people of another species than those of %s", s.Name, col.Name)
	}
	room := s.Stats.PeopleCapacity() - s.Colonists
	if room <= 0 {
		return fmt.Errorf("%s has no room for colonists", s.Name)
	}
	if col.Population() < 2*room {
		return fmt.Errorf("%s has too few people to spare %s", col.Name, formatPeople(room))
	}
	s.Colonists += col.takePeople(room)
	s.Settlers = col.Species
	return nil
}
