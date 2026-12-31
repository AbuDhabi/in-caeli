package game

import (
	"image/color"
	"slices"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// halo is a set of kinds of colonies at a place. Each kind is a ring around the
// star or body on the maps (human).
type halo uint8

const (
	haloOwn halo = 1 << iota
	haloHuman
	haloAlien
	haloHostile // of any species
)

const (
	haloWidth = 2   // px, before device scale
	haloStep  = 3.5 // px between rings, before device scale
)

// haloColors are in the order of the kinds, from the innermost ring outward.
var haloColors = [...]color.RGBA{colorHome, {0xf0, 0xd8, 0x50, 0xff}, colorAlien, colorEnemy}

// colors returns the colors of the rings of h, the innermost first.
func (h halo) colors() []color.RGBA {
	var cs []color.RGBA
	for i, c := range haloColors {
		if h&(1<<i) != 0 {
			cs = append(cs, c)
		}
	}
	return cs
}

// hostile reports whether p is an enemy as far as the player knows: at war with
// them, or in contact and hostile.
func hostile(p *sim.Polity) bool {
	return p.War || p.Contact == sim.Contacted && p.Attitude == sim.Hostile
}

// polityHalo returns the kind of the colonies of p: none if the player does not
// know of it.
func polityHalo(p *sim.Polity) halo {
	switch {
	case p.Contact == sim.NoContact:
		return 0
	case hostile(p):
		return haloHostile
	case p.Level >= 4:
		return haloAlien
	}
	return haloHuman
}

// systemHalos returns the kinds of colonies in each system that has any.
func systemHalos(w *sim.World) map[sim.SystemID]halo {
	hs := map[sim.SystemID]halo{}
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Ours() {
			hs[w.SystemOf(c.Body)] |= haloOwn
		}
	}
	for i := range w.Polities {
		p := &w.Polities[i]
		if h := polityHalo(p); h != 0 {
			for _, s := range p.Systems {
				hs[s] |= h
			}
		}
	}
	return hs
}

// bodyHalos returns the kinds of colonies at each body that has any. A moon too
// close to its planet to be among the shown bodies adds its own to the planet.
func bodyHalos(w *sim.World, shown map[sim.BodyID]bool) map[sim.BodyID]halo {
	hs := map[sim.BodyID]halo{}
	for i := range w.Colonies {
		switch c := &w.Colonies[i]; {
		case c.Gone() || w.UnderWay(c):
		case c.Ours():
			hs[c.Body] |= haloOwn
		default:
			hs[c.Body] |= polityHalo(&w.Polities[c.Owner-1])
		}
	}
	for id, h := range hs {
		if b := &w.Bodies[id]; !shown[id] && !b.Kind.IsBelt() && shown[b.Parent] {
			hs[b.Parent] |= h
		}
	}
	return hs
}

// holders returns the known polities other than the player's in system id.
func holders(w *sim.World, id sim.SystemID) []*sim.Polity {
	var ps []*sim.Polity
	for i := range w.Polities {
		if p := &w.Polities[i]; p.Contact != sim.NoContact && slices.Contains(p.Systems, id) {
			ps = append(ps, p)
		}
	}
	return ps
}
