package sim

import (
	"fmt"
	"math"
	"slices"
)

// SettlementHabitability is the lowest habitability where colonists live
// outside habitats and the colony grows on its own.
const SettlementHabitability = 30

// kitFuelDays is the days of fissiles a colony kit's nuclear plant comes
// with: a reactor's first load.
const kitFuelDays = 360

// colonyKits are the facilities a new colony starts with, by type: what the
// colony module unpacks. An automated site also gets a mine on the body's
// first deposit, added in FoundColony.
var colonyKits = [...][]Facility{
	Settlement:    {{Type: Farm, Product: Food, Count: 1}, {Type: NuclearPlant, Count: 1}},
	Habitat:       {{Type: HabitatModule, Count: 1}, {Type: Farm, Product: Food, Count: 1}, {Type: NuclearPlant, Count: 1}},
	Outpost:       {{Type: NuclearPlant, Count: 1}},
	AutomatedSite: {{Type: NuclearPlant, Count: 1}},
}

// FoundColony uses a ship in orbit to found a colony on its body. A ship
// with colonists founds a settlement on a habitable body and a habitat
// elsewhere; a ship without colonists leaves its crew as an outpost; a
// fully automated ship founds an unmanned automated site, worked by
// robots. The ship's cargo becomes the colony's stock, and the ship is
// used up.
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
	if !s.Stats.Automated && s.Stats.Colonists == 0 && s.Stats.Passengers > 0 {
		return fmt.Errorf("%s carries passengers between colonies and cannot found one", s.Name)
	}
	var people int64
	typ := Outpost
	switch {
	case s.Stats.Automated:
		typ = AutomatedSite
	case s.Colonists > 0 && body.Habitability >= SettlementHabitability:
		typ, people = Settlement, s.Colonists
	case s.Colonists > 0:
		typ, people = Habitat, s.Colonists
	default:
		people = int64(s.Crew)
	}
	if typ != AutomatedSite && people == 0 {
		return fmt.Errorf("%s has nobody to found a colony with", s.Name)
	}
	col := Colony{
		ID: ColonyID(len(w.Colonies)), Name: body.Name, Body: s.Body, Type: typ,
		Stock:        s.Cargo,
		Construction: DefaultConstruction(),
		Milestone:    milestoneBelow(people),
	}
	if people > 0 {
		col.Pops = []Pop{{Species: "human", Size: people, Needs: [NumNeeds]float64{1, 1, 1, 1}}}
	} else {
		col.Stability = 100 // unmanned: no one to grow discontent
	}
	for _, f := range colonyKits[typ] {
		col.addFacilities(f.Type, f.Product, f.Count)
	}
	col.Stock[Fissiles] += kitFuelDays * FissionFuel // the kit's nuclear plant comes fuelled
	// Every kit also holds the start of a local industry, since freighters
	// cannot carry the millions of tonnes a facility costs (decision,
	// human): mines for the body's silicates and metals, a refinery for
	// alloys where there are metals, a components factory and a yard.
	for _, d := range body.Deposits {
		if d.Amount > 0 && (d.Resource == Silicates || d.Resource == Metals) && col.Count(Mine, d.Resource) == 0 {
			col.addFacilities(Mine, d.Resource, 1)
		}
	}
	if col.Count(Mine, Metals) > 0 {
		col.addFacilities(Refinery, Alloys, 1)
	}
	col.addFacilities(Factory, Components, 1)
	col.addFacilities(ConstructionYard, 0, 1)
	if typ == AutomatedSite {
		for _, d := range body.Deposits {
			if d.Amount > 0 && col.Count(Mine, d.Resource) == 0 {
				col.addFacilities(Mine, d.Resource, 1)
				break
			}
		}
	}
	unloadKits(s, &col)
	w.Colonies = append(w.Colonies, col)
	if int(col.Body) < len(w.Surveys) && w.Surveys[col.Body].Level < LandedSurvey {
		w.Surveys[col.Body].Level = LandedSurvey // the colonists see for themselves
		w.updateLife(col.Body)
	}
	w.removeShip(s.ID)
	if typ == AutomatedSite {
		w.event(EventColonyFounded, col.ID, false, "Founded an automated site on %s", body.Name)
	} else {
		w.event(EventColonyFounded, col.ID, false, "Founded a %v on %s, with %s",
			typ, body.Name, formatPeople(people))
	}
	return nil
}

// removeShip deletes ship id.
func (w *World) removeShip(id ShipID) {
	w.Ships = slices.DeleteFunc(w.Ships, func(s Ship) bool { return s.ID == id })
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
	if s.Stats.Automated {
		return fmt.Errorf("%s is fully automated and carries no people", s.Name)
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

// gravityHealth is how much each doubling of surface gravity away from 1 g
// divides births and multiplies deaths in a settlement.
const gravityHealth = 0.15

// GravityStrain returns what colony c's surface gravity divides births and
// multiplies deaths by: 1 at 1 g. Only settlements feel it; habitats and
// outposts are built to cope.
func (w *World) GravityStrain(c *Colony) float64 {
	g := w.Bodies[c.Body].Gravity()
	if c.Type != Settlement || !(g >= MinGravity && g <= MaxGravity) {
		return 1
	}
	return 1 + gravityHealth*math.Abs(math.Log2(g))*max(0, w.Modifier(ModGravityStrain))
}

// settle makes colony c a settlement when its world's habitability reaches
// SettlementHabitability, and a habitat when it falls below. Other types
// stay as they are.
func (w *World) settle(c *Colony) {
	if c.Type != Settlement && c.Type != Habitat {
		return
	}
	typ := Habitat
	if w.Bodies[c.Body].Habitability >= SettlementHabitability {
		typ = Settlement
	}
	if typ == c.Type {
		return
	}
	c.Type = typ
	if c.Owner != 0 {
		return
	}
	if typ == Settlement {
		w.event(EventColonyFounded, c.ID, false, "%s: people can now live outside the habitats; it is a settlement", c.Name)
	} else {
		w.event(EventColonyFounded, c.ID, false, "%s: the world can no longer support people outside habitats; it is a habitat colony", c.Name)
	}
}
