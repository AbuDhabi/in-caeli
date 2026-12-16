package sim

import (
	"fmt"
	"slices"
)

// SettlementHabitability is the lowest habitability where colonists live
// outside habitats and the colony grows on its own.
const SettlementHabitability = 50

// colonyKits are the facilities a new colony starts with, by type: what the
// colony module unpacks.
var colonyKits = [...][]Facility{
	Settlement: {{Type: Farm, Product: Food, Count: 1}, {Type: PowerPlant, Count: 1}},
	Habitat:    {{Type: HabitatModule, Count: 1}, {Type: Farm, Product: Food, Count: 1}, {Type: PowerPlant, Count: 1}},
	Outpost:    {{Type: PowerPlant, Count: 1}},
}

// FoundColony uses a ship in orbit to found a colony on its body. A ship
// with colonists founds a settlement on a habitable body and a habitat
// elsewhere; a ship without colonists leaves its crew as an outpost. The
// ship's cargo becomes the colony's stock, and the ship is used up.
type FoundColony struct {
	Ship ShipID
	Name string // "" uses the body's name
}

func (c FoundColony) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if s.Trip != nil {
		return fmt.Errorf("%s is travelling", s.Name)
	}
	body := &w.Bodies[s.Body]
	if body.Kind == KindStar {
		return fmt.Errorf("cannot found a colony on a star")
	}
	if err := w.inhabited(s.Body); err != nil {
		return err
	}
	if w.ColonyAt(s.Body) != nil {
		return fmt.Errorf("%s already has a colony", body.Name)
	}
	if s.Stats.Colonists == 0 && s.Stats.Passengers > 0 {
		return fmt.Errorf("%s carries passengers between colonies and cannot found one", s.Name)
	}
	people := s.Colonists
	typ := Outpost
	switch {
	case people > 0 && body.Habitability >= SettlementHabitability:
		typ = Settlement
	case people > 0:
		typ = Habitat
	default:
		people = int64(s.Crew)
	}
	if people == 0 {
		return fmt.Errorf("%s has nobody to found a colony with", s.Name)
	}
	name := c.Name
	if name == "" {
		name = body.Name
	}
	col := Colony{
		ID: ColonyID(len(w.Colonies)), Name: name, Body: s.Body, Type: typ,
		Pops:         []Pop{{Species: "human", Size: people, Needs: [NumNeeds]float64{1, 1, 1, 1}}},
		Stock:        s.Cargo,
		Construction: DefaultConstruction(),
		Milestone:    milestoneBelow(people),
	}
	for _, f := range colonyKits[typ] {
		col.addFacilities(f.Type, f.Product, f.Count)
	}
	w.Colonies = append(w.Colonies, col)
	if int(col.Body) < len(w.Surveys) && w.Surveys[col.Body].Level < LandedSurvey {
		w.Surveys[col.Body].Level = LandedSurvey // the colonists see for themselves
		w.updateLife(col.Body)
	}
	w.removeShip(s.ID)
	w.event(EventColonyFounded, col.ID, false, "Founded %s, a %v on %s, with %s",
		name, typ, body.Name, formatPeople(people))
	return nil
}

// canAssemble returns why ship s cannot assemble facility t making p at
// the player colony it orbits, or nil.
func (w *World) canAssemble(s *Ship, t FacilityType, p Resource) error {
	col := w.ColonyAt(s.Body)
	if s.Trip != nil || col == nil || col.Owner != 0 {
		return fmt.Errorf("%s is not at one of our colonies", s.Name)
	}
	if t >= NumFacilityTypes || !t.validProduct(p) {
		return fmt.Errorf("bad facility %v (%v)", t, p)
	}
	if !w.FacilityAvailable(t) {
		return fmt.Errorf("%v needs a technology first", t)
	}
	if t == Mine && !w.Minable(col, p) {
		return fmt.Errorf("%s has no %v to mine", col.Name, p)
	}
	for _, a := range Facilities[t].Cost {
		if s.Cargo[a.Resource] < a.Tonnes {
			return fmt.Errorf("%s needs %.0f t of %v in its cargo", s.Name, a.Tonnes, a.Resource)
		}
	}
	return nil
}

// Assemblable returns the facilities ship s can assemble where it is now.
func (w *World) Assemblable(s *Ship) []BuildItem {
	var its []BuildItem
	for t := range NumFacilityTypes {
		ps := Facilities[t].Products
		if len(ps) == 0 {
			ps = []Resource{0}
		}
		for _, p := range ps {
			if w.canAssemble(s, t, p) == nil {
				its = append(its, BuildItem{Type: t, Product: p})
			}
		}
	}
	return its
}

// removeShip deletes ship id.
func (w *World) removeShip(id ShipID) {
	w.Ships = slices.DeleteFunc(w.Ships, func(s Ship) bool { return s.ID == id })
}

// BuildFromShip assembles a prefabricated facility at the colony a ship
// orbits, paid from the ship's cargo. Construction ships carry the goods.
type BuildFromShip struct {
	Ship    ShipID
	Type    FacilityType
	Product Resource
}

func (c BuildFromShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if err := w.canAssemble(s, c.Type, c.Product); err != nil {
		return err
	}
	col := w.ColonyAt(s.Body)
	cost := Facilities[c.Type].Cost
	for _, a := range cost {
		s.Cargo.Take(a.Resource, a.Tonnes)
	}
	col.addFacilities(c.Type, c.Product, 1)
	w.event(EventConstructionDone, col.ID, false, "%s: %s assembled %s", col.Name, s.Name, ItemName(c.Type, c.Product))
	return nil
}

// Settle moves the colonists of a ship in orbit into the player colony
// there. Unlike FoundColony, the ship is not used up: it can go back for
// more colonists.
type Settle struct{ Ship ShipID }

func (c Settle) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col := w.ColonyAt(s.Body)
	if s.Trip != nil || col == nil || col.Owner != 0 {
		return fmt.Errorf("%s is not at one of our colonies", s.Name)
	}
	if s.Colonists == 0 {
		return fmt.Errorf("%s carries no colonists", s.Name)
	}
	n := s.Colonists
	col.addPeople(n)
	s.Colonists = 0
	w.event(EventColonyFounded, col.ID, false, "%s: %s brought %s colonists", col.Name, s.Name, formatPeople(n))
	return nil
}

// addPeople adds n humans to colony c.
func (c *Colony) addPeople(n int64) {
	for i := range c.Pops {
		if c.Pops[i].Species == "human" {
			c.Pops[i].Size += n
			return
		}
	}
	c.Pops = append(c.Pops, Pop{Species: "human", Size: n, Needs: [NumNeeds]float64{1, 1, 1, 1}})
}

// LoadColonists fills a ship's colony module or passenger cabins with
// people from the player colony it orbits. It takes at most half the
// colony's people.
type LoadColonists struct{ Ship ShipID }

func (c LoadColonists) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col := w.ColonyAt(s.Body)
	if s.Trip != nil || col == nil || col.Owner != 0 {
		return fmt.Errorf("%s is not at one of our colonies", s.Name)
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
