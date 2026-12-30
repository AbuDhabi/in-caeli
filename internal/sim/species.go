package sim

import (
	"fmt"
	"math"
	"slices"
)

// People of alien species as part of our polity: where they can live, and what
// they do as crews, colonists and soldiers (human). See
// docs/design/life.md#subject-species.

// Needs are the conditions that a species is made for: those of its home world.
type Needs struct {
	Gravity     float64 // Earth gravities
	Temperature float64 // K
	Pressure    float64 // atm of air with a fifth of oxygen
}

// Humans are the needs of humans.
var Humans = Needs{Gravity: 1, Temperature: idealTemp, Pressure: 1}

// disciplineStrength is the share of the strength of soldiers and militia that
// a point of hierarchy adds.
const disciplineStrength = 0.1

// setNeeds has the species of alien polity p need what its home world offers,
// once that exists.
func (w *World) setNeeds(p *Polity) {
	if p.Home != NoBody && p.Species.Needs == (Needs{}) {
		b := &w.Bodies[p.Home]
		p.Species.Needs = Needs{b.Gravity(), b.Temperature, b.atm()}
	}
}

// speciesNeeds returns what species id needs. Until its home world is known it passes
// for that of humans.
func (w *World) speciesNeeds(id PolityID) Needs {
	if id != 0 {
		if n := w.polity(id).Species.Needs; n != (Needs{}) {
			return n
		}
	}
	return Humans
}

// worldNeeds returns whom terraforming at colony c is for: the species of the
// most populous colony on that world under the same government. Else two
// processors there could undo each other's work.
func (w *World) worldNeeds(c *Colony) Needs {
	most := c
	for o := range w.ColoniesAt(c.Body) {
		if o.Species != c.Species && o.Owner == c.Owner && o.Type == Surface && o.Population() > most.Population() {
			most = o
		}
	}
	return w.speciesNeeds(most.Species)
}

// HabitabilityFor returns the habitability of body b for species id, 0 to 100.
func (w *World) HabitabilityFor(id PolityID, b *Body) int {
	c := w.conditions(b, w.speciesNeeds(id))
	return c.Habitability()
}

// Subjects returns the alien polities whose species live in colonies of ours.
func (w *World) Subjects() []*Polity {
	var ps []*Polity
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Ours() && c.Species != 0 && c.Population() > 0 {
			if p := w.polity(c.Species); !slices.Contains(ps, p) {
				ps = append(ps, p)
			}
		}
	}
	return ps
}

// SpeciesName returns the name of species id, or "human".
func (w *World) SpeciesName(id PolityID) string {
	if id == 0 {
		return "human"
	}
	return w.polity(id).Species.Name
}

// surfaceOf returns the colony of species id on the surface of body b, or nil.
func (w *World) surfaceOf(b BodyID, id PolityID) *Colony {
	return w.biggest(b, func(c *Colony) bool { return c.Type == Surface && c.Species == id })
}

// Accepts returns why people of species id cannot join colony c, or nil.
// Species live apart (human): each has its own colonies, and an empty one is
// for the first who come.
func (w *World) Accepts(c *Colony, id PolityID) error {
	switch {
	case c.Species == id, c.Population() == 0 && (c.Type != Surface || w.surfaceOf(c.Body, id) == nil):
		return nil
	case c.Species == 0:
		return fmt.Errorf("%s is a colony of humans, not of the %s", c.Name, w.SpeciesName(id))
	case id == 0:
		return fmt.Errorf("%s is a colony of the %s, not of humans", c.Name, w.SpeciesName(c.Species))
	}
	return fmt.Errorf("%s is a colony of the %s, not of the %s", c.Name, w.SpeciesName(c.Species), w.SpeciesName(id))
}

// roomFor returns how many people colony c holds if species id lives there.
func (w *World) roomFor(c *Colony, id PolityID) float64 {
	if c.Species == id {
		return c.capacity(w)
	}
	as := *c
	as.Species = id
	return as.capacity(w)
}

// adopt makes empty colony c one of species id.
func (w *World) adopt(c *Colony, id PolityID) {
	if c.Species == id {
		return
	}
	c.Species, c.Settled, c.Pops = id, id != 0, nil
	name := w.Bodies[c.Body].Name
	if id != 0 {
		p := w.polity(id)
		name, c.Pops = alienName(name, p), []Pop{{Species: p.Species.Name}}
	}
	if c.Type == Surface {
		c.Name = name
	}
}

// settle has n people of species id join colony c. If they are the first there,
// it is theirs; few enough to accept among others, such as a crew, blend in.
func (w *World) settle(c *Colony, n int64, id PolityID) {
	if n > 0 && c.Population() == 0 {
		w.adopt(c, id)
	}
	c.addPeople(n)
}

// deserted has colony c of ours, which people of another species founded, wait
// for new people after the last of them left or died. A second colony of humans
// on one world would make no sense, so there it is gone.
func (w *World) deserted(c *Colony) {
	w.event(EventLifeFound, c.ID, false, "Nobody is left at %s", c.Name)
	if c.Type == Surface && w.SurfaceColony(c.Body) != nil {
		w.remove(c)
		return
	}
	w.adopt(c, 0)
}

// Founders returns the species that would live in a colony that s founds.
func (s *Ship) Founders() PolityID {
	switch {
	case s.Colonists > 0:
		return s.Settlers
	case s.Crew > 0:
		return s.Species
	}
	return 0
}

// Prowess returns what the traits of species id multiply the strength of its
// soldiers and militia by; humans have 1.
func (w *World) Prowess(id PolityID) float64 {
	if id == 0 {
		return 1
	}
	return w.polity(id).Species.prowess()
}

func (s *Species) prowess() float64 {
	return (1 + riskStrength*float64(s.Psych[Risk])) * (1 + disciplineStrength*float64(s.Psych[Hierarchy]))
}

// skill returns the mean Prowess of the soldiers of f, who are of the species of
// the colonies that trained them.
func (w *World) skill(f force) float64 {
	of := func(id ColonyID) float64 {
		if int(id) >= len(w.Colonies) {
			return 1
		}
		return w.Prowess(w.Colonies[id].Species)
	}
	sum, home := 0.0, 1.0
	for _, o := range *f.from {
		sum += o.Share * of(o.Colony)
		home -= o.Share
	}
	return sum + math.Max(0, home)*of(f.home)
}

// Skill returns what the species of the soldiers in units u at colony c
// multiplies their strength by.
func (w *World) Skill(c *Colony, u Unit) float64 {
	if u != UnitArmy && u != UnitMarines {
		return 1
	}
	return w.skill(c.force(u))
}

// landed returns the strength at colony c, before technology, of the soldiers
// that force returns for each unit: those stationed there or aboard a ship.
func (w *World) landed(c *Colony, force func(Unit) force) float64 {
	army, marines := force(UnitArmy), force(UnitMarines)
	return landing(c, *army.n*w.skill(army)+*force(UnitRobotArmy).n, *marines.n*w.skill(marines)+*force(UnitRobotMarines).n)
}
