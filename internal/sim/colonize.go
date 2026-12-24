package sim

import (
	"fmt"
	"slices"
)

// kitFuelDays is the days of fissiles a nuclear plant comes with: a
// reactor's first load.
const kitFuelDays = 360

// colonyKit is what each colony module unpacks: one compact habitat, farm
// and nuclear plant, sized for its 8 000 colonists and the crew. The module weighs and
// costs what they cost (decision, human), and takes their build work in
// place of the per-tonne ship work.
var colonyKit = []Facility{
	{Type: CompactHabitat, Count: 1},
	{Type: CompactFarm, Product: Food, Count: 1},
	{Type: CompactNuclearPlant, Count: 1},
}

// initColonyModule adds the kit's mass, cost and build work, and the mass
// of the supplies on board, to the colony modules. It runs after the
// compact facilities are set up.
func initColonyModule() {
	for _, t := range []ComponentType{CompColonyModule, CompCryoColonyModule} {
		m := &ShipComponents[t]
		m.Work = m.Mass / tonne * ShipDaysPerTonne
		m.Mass += m.Supplies * FoodPerPerson * tonne
		for _, f := range colonyKit {
			info := &Facilities[f.Type]
			m.Mass += f.Type.Mass() * tonne
			m.Work += info.Work
			for _, a := range info.Cost {
				i := slices.IndexFunc(m.Cost, func(b Amount) bool { return b.Resource == a.Resource })
				if i < 0 {
					m.Cost = append(m.Cost, a)
				} else {
					m.Cost[i].Tonnes += a.Tonnes
				}
			}
		}
	}
}

// FoundColony uses a ship in orbit to found a colony on its body. Only a
// ship with a colony module can (decision, human). Its colonists and crew
// settle there; a ship without colonists leaves its crew, and an automated
// ship without colonists founds an empty colony that people can join later. The
// colony is on the surface of a body that has one, and a habitat elsewhere. Each
// colony module unpacks its kit, a relay on board becomes a compact relay,
// the ship's cargo becomes the colony's stock and its facility kits are
// assembled, and the ship is used up.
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
	modules := int(s.Stats.Colonists / ShipComponents[CompColonyModule].Colonists)
	if modules == 0 {
		return fmt.Errorf("%s has no colony module", s.Name)
	}
	people := s.Colonists + int64(s.Crew) // the crew stays: the ship is used up
	typ := Habitat
	if body.Kind.IsSolid() {
		typ = Surface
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
		col.Stability = 100 // empty: no one to grow discontent
	}
	for _, f := range colonyKit {
		if typ == Surface && Facilities[f.Type].Housing > 0 {
			continue // people live on the surface
		}
		col.addFacilities(f.Type, f.Product, f.Count*modules)
	}
	if s.Stats.Relay {
		col.addFacilities(CompactRelay, 0, 1)
	}
	col.Stock[Fissiles] += float64(modules) * kitFuelDays * FissionFuel / CompactScale // the kit's plant comes fuelled
	unloadKits(s, &col)
	w.Colonies = append(w.Colonies, col)
	if int(col.Body) < len(w.Surveys) && w.Surveys[col.Body].Level < LandedSurvey {
		w.Surveys[col.Body].Level = LandedSurvey // the colonists see for themselves
		w.updateLife(col.Body)
	}
	w.removeShip(s.ID)
	if people == 0 {
		w.event(EventColonyFounded, col.ID, false, "Founded an empty %v on %s", typ, body.Name)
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
