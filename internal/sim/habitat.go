package sim

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Orbital habitats, and colonies that share a body. See
// docs/design/ships.md#orbital-habitats.

// HabitatInfo describes a type of orbital habitat.
type HabitatInfo struct {
	Name   string
	People float64 // how many it holds
	Points float64 // industry points to build it
	Mass   float64 // kg, for the tug that moves it
	Tech   TechID
	Belt   bool // built only in belts
	Rock   bool // in a belt made from local rock, which is free
}

// habitatPeople is how many people the smallest habitats hold.
const habitatPeople = 1e5

// Habitats is the habitat table, indexed by ColonyType. Surface is no habitat
// and has only a name.
var Habitats = [NumColonyTypes]HabitatInfo{
	Surface:           {Name: "surface colony"},
	StandardHabitat:   {Name: "standard habitat", People: 1e5, Points: 1.5e5, Mass: 2e5 * tonne, Tech: TechLifeSupport},
	RotatingHabitat:   {Name: "rotating habitat", People: 1e5, Points: 2.5e5, Mass: 3e5 * tonne, Tech: TechSpinHabitats},
	InflatableHabitat: {Name: "inflatable habitat", People: 1e5, Points: 8e4, Mass: 1e5 * tonne, Tech: TechInflatableHabitats},
	AsteroidHabitat:   {Name: "asteroid habitat", People: 1e6, Points: 2.5e5, Mass: 1e7 * tonne, Tech: TechAsteroidHollowing, Belt: true, Rock: true},
	ONeillCylinder:    {Name: "O'Neill cylinder", People: 1e7, Points: 5e6, Mass: 1e8 * tonne, Tech: TechONeillCylinders, Rock: true},
	McKendreeCylinder: {Name: "McKendree cylinder", People: 1e10, Points: 2e8, Mass: 1e11 * tonne, Tech: TechDiamondoid, Rock: true},
}

// FreeHabitat reports whether a habitat of type t at body b is made from local
// rock. It then costs no industry points, but takes the builder as long as if
// it did (human).
func (w *World) FreeHabitat(t ColonyType, b BodyID) bool {
	return Habitats[t].Rock && w.Bodies[b].Kind.IsBelt()
}

// SuitsHabitat reports why no habitat of type t can be built at body b, or
// nil.
func (w *World) SuitsHabitat(t ColonyType, b BodyID) error {
	switch h := &Habitats[t]; {
	case !w.Research.Known[h.Tech]:
		return fmt.Errorf("%v needs a technology first", t)
	case h.Belt && !w.Bodies[b].Kind.IsBelt():
		return fmt.Errorf("%v can only be built in a belt", t)
	}
	return nil
}

// habitatName returns the first free name for a habitat at body b.
func (w *World) habitatName(b BodyID) string {
	for n := 1; ; n++ {
		name := fmt.Sprintf("%s habitat %d", w.Bodies[b].Name, n)
		if !slices.ContainsFunc(w.Colonies, func(c Colony) bool { return c.Name == name }) {
			return name
		}
	}
}

// addHabitat puts a new, empty habitat of type t at body b.
func (w *World) addHabitat(t ColonyType, b BodyID, builder string) {
	col := Colony{ID: ColonyID(len(w.Colonies)), Name: w.habitatName(b), Body: b, Type: t,
		Construction: Automatic, Faction: w.Ruling(), Stability: 100} // empty: no one to grow discontent
	w.startJobs(&col)
	col.Loyalty = w.LoyaltyTarget(&col)
	w.Colonies = append(w.Colonies, col)
	if int(b) < len(w.Surveys) {
		w.Surveys[b].Level = max(w.Surveys[b].Level, OrbitalSurvey)
	}
	w.event(EventColonyFounded, col.ID, false, "%s: built %s, an empty %v", builder, col.Name, t)
}

// ColoniesAt returns the colonies on and around body b, of any owner.
func (w *World) ColoniesAt(b BodyID) iter.Seq[*Colony] {
	return func(yield func(*Colony) bool) {
		for i := range w.Colonies {
			if c := &w.Colonies[i]; c.Body == b && c.Owner != noOwner && !yield(c) {
				return
			}
		}
	}
}

// ownAt returns the player's most populous colony at body b that has what
// has asks for (nil: anything), or nil. A habitat under way is at no body.
func (w *World) ownAt(b BodyID, has func(*Colony) bool) *Colony {
	return w.biggest(b, func(c *Colony) bool { return c.Owner == 0 && !w.UnderWay(c) && (has == nil || has(c)) })
}

// biggest returns the most populous colony at body b that ok accepts, or nil.
func (w *World) biggest(b BodyID, ok func(*Colony) bool) *Colony {
	var best *Colony
	for c := range w.ColoniesAt(b) {
		if ok(c) && (best == nil || c.Population() > best.Population()) {
			best = c
		}
	}
	return best
}

// SurfaceColony returns the colony of humans on the surface of body b, or nil.
func (w *World) SurfaceColony(b BodyID) *Colony {
	return w.biggest(b, func(c *Colony) bool { return c.Type == Surface && c.Species == 0 })
}

// OwnColonies returns the player's colonies at body b, as far as they know
// (see Colony.Ours), the one on the surface first.
func (w *World) OwnColonies(b BodyID) []*Colony {
	var own []*Colony
	for c := range w.ColoniesAt(b) {
		if c.Ours() {
			own = append(own, c)
		}
	}
	slices.SortStableFunc(own, func(a, b *Colony) int { return cmp.Compare(min(a.Type, 1), min(b.Type, 1)) })
	return own
}

// renameColonies has the colonies at body b follow its new name: a surface
// colony carries it, and habitats start with it.
func (w *World) renameColonies(b BodyID, old, name string) {
	for c := range w.ColoniesAt(b) {
		if c.Species != 0 {
			c.Name = alienName(name, w.polity(c.Species))
		} else if c.Type == Surface {
			c.Name = name
		} else if suffix, ok := strings.CutPrefix(c.Name, old+" "); ok {
			c.Name = name + " " + suffix
		}
	}
}
