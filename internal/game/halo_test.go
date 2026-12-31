package game

import (
	"image/color"
	"slices"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestPolityHalo(t *testing.T) {
	for _, c := range []struct {
		p    sim.Polity
		want halo
	}{
		{sim.Polity{Level: 6, War: true}, 0}, // unknown to the player
		{sim.Polity{Level: 6, Contact: sim.Found, Attitude: sim.Hostile}, haloAlien},
		{sim.Polity{Level: 6, Contact: sim.Contacted, Attitude: sim.Wary}, haloAlien},
		{sim.Polity{Level: 6, Contact: sim.Contacted, Attitude: sim.Hostile}, haloHostile},
		{sim.Polity{Level: 4, Contact: sim.Contacted, War: true}, haloHostile},
		{sim.Polity{Level: -1, Contact: sim.Contacted, Attitude: sim.Neutral}, haloHuman},
		{sim.Polity{Level: -1, Contact: sim.Contacted, War: true}, haloHostile},
		{sim.Polity{Level: sim.MachineLevel, Contact: sim.Contacted, Attitude: sim.Hostile}, haloHostile},
	} {
		if got := polityHalo(&c.p); got != c.want {
			t.Errorf("%+v: %b, want %b", c.p, got, c.want)
		}
	}
}

func TestHalos(t *testing.T) {
	w := &sim.World{Systems: make([]sim.System, 3), Bodies: []sim.Body{{}, {System: 1}, {System: 2}}}
	w.Polities = []sim.Polity{
		{ID: 1, Name: "Far Realm", Level: 6, Contact: sim.Contacted, Systems: []sim.SystemID{0, 1}},
		{ID: 2, Name: "Free State", Level: -1, Contact: sim.Contacted, War: true, Systems: []sim.SystemID{0}},
		{ID: 3, Name: "Secret", Level: 6, Systems: []sim.SystemID{0, 2}},
	}
	w.Colonies = []sim.Colony{{}, {ID: 1, Owner: 1}, {ID: 2, Owner: 2}, {ID: 3, Owner: 3}, {ID: 4, Owner: -1, Body: 1}, {ID: 5, Owner: 3, Body: 2}}
	all := haloOwn | haloAlien | haloHostile
	if hs := systemHalos(w); hs[0] != all || hs[1] != haloAlien || hs[2] != 0 {
		t.Errorf("systems %v", hs)
	}
	if hs := bodyHalos(w, map[sim.BodyID]bool{0: true, 1: true, 2: true}); hs[0] != all || hs[1] != 0 || hs[2] != 0 {
		t.Errorf("bodies %v", hs)
	}
	w.Bodies[2].Parent = 1 // now a moon with a colony of ours
	w.Colonies[5].Owner = 0
	if hs := bodyHalos(w, map[sim.BodyID]bool{1: true}); hs[1] != haloOwn {
		t.Errorf("a hidden moon leaves its planet %b", hs[1])
	}
	if hs := bodyHalos(w, map[sim.BodyID]bool{1: true, 2: true}); hs[1] != 0 || hs[2] != haloOwn {
		t.Errorf("a shown moon: planet %b, moon %b", hs[1], hs[2])
	}
	if got := all.colors(); !slices.Equal(got, []color.RGBA{colorHome, colorAlien, colorEnemy}) {
		t.Errorf("colors %v", got)
	}
	if ps := holders(w, 0); len(ps) != 2 {
		t.Errorf("%d polities hold the system, want the 2 known ones", len(ps))
	}
}
