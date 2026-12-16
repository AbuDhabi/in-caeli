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
	if w.colonyAt(s.Body) != nil {
		return fmt.Errorf("%s already has a colony", body.Name)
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
	col := w.colonyAt(s.Body)
	if s.Trip != nil || col == nil {
		return fmt.Errorf("%s is not at a colony", s.Name)
	}
	if c.Type >= NumFacilityTypes || !c.Type.validProduct(c.Product) {
		return fmt.Errorf("bad facility %v (%v)", c.Type, c.Product)
	}
	if !w.FacilityAvailable(c.Type) {
		return fmt.Errorf("%v needs a technology first", c.Type)
	}
	cost := Facilities[c.Type].Cost
	for _, a := range cost {
		if s.Cargo[a.Resource] < a.Tonnes {
			return fmt.Errorf("%s needs %.0f t of %v in its cargo", s.Name, a.Tonnes, a.Resource)
		}
	}
	for _, a := range cost {
		s.Cargo.Take(a.Resource, a.Tonnes)
	}
	col.addFacilities(c.Type, c.Product, 1)
	w.event(EventConstructionDone, col.ID, false, "%s: %s assembled %s", col.Name, s.Name, ItemName(c.Type, c.Product))
	return nil
}
