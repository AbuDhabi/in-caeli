package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// A destination picked on a map sends the selected ships there and goes back
// to F7; a refused one leaves the map open for another click.
func TestPickDestination(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	w := g.world
	home := w.HomeSystem()
	near := sim.SystemID(-1)
	for i := range w.Systems {
		if s := &w.Systems[i]; s.ID != home && s.Detected && !s.Visited && (near < 0 || w.SystemDistance(s.ID, home) < w.SystemDistance(near, home)) {
			near = s.ID
		}
	}
	for i := range 3 {
		sh := &w.Ships[i]
		sh.Stats = w.Classes[2].Stats() // a warp scout
		sh.Supplies, sh.Propellant, sh.WarpFuel = 1e9, sh.Stats.Propellant, 1000
	}
	button := func(text string) {
		t.Helper()
		g.current = navFleets
		g.relayout()
		l := g.rowsIn(splitShares(g.frame.main.Inset(g.p.Pad()), fleetShares, g.p.Pad())[2])
		g.screens[navFleets].(*fleetsScreen).targetsColumn(l)
		i := slices.IndexFunc(l.its, func(it item) bool { return it.text == text })
		if i < 0 {
			t.Fatalf("no button %q", text)
		}
		if g.fitText(l.its[i]) != text {
			t.Errorf("%q is cut", text)
		}
		l.its[i].do()
		g.relayout()
	}
	click := func(x, y float64) {
		t.Helper()
		g.in.X, g.in.Y, g.in.Pressed = x, y, true
		if err := g.screens[g.current].Update(); err != nil {
			t.Fatal(err)
		}
		g.in.Pressed = false
	}
	double := func(x, y float64) { t.Helper(); click(x, y); click(x, y) }
	sm, gm := g.screens[navSystem].(*systemMap), g.screens[navGalaxy].(*galaxyMap)

	// One ship, on the system map.
	g.setShips([]sim.ShipID{1})
	button("Pick on system map")
	if !g.picking || g.current != navSystem || g.pickHint() == "" {
		t.Fatalf("picking %v on screen %d", g.picking, g.current)
	}
	click(-1, -1) // lays the map out; hits nothing
	at := func(b sim.BodyID) (x, y float64) { return sm.cam.WorldToScreen(w.BodyPosition(b, w.Time)) }
	double(at(w.Home))
	if !g.picking || w.Ships[0].Trip != nil || !strings.Contains(g.notice, "already at") {
		t.Errorf("picking its own place: still picking %v, notice %q", g.picking, g.notice)
	}
	var to sim.BodyID = sim.NoBody
	for _, v := range sm.views() {
		if b := w.Bodies[v.id]; v.id != w.Home && b.Kind != sim.KindStar && g.frame.main.Contains(v.x, v.y) && sm.bodyAt(v.x, v.y) == v.id {
			to = v.id
		}
	}
	click(at(to))
	if !g.picking || w.Ships[0].Trip != nil {
		t.Error("a single click sent the ship")
	}
	if x, y := at(to); g.selected != to || g.ship != 1 || sm.bodyAt(x, y) != to || !g.frame.main.Contains(x, y) || x != g.in.X || y != g.in.Y {
		t.Errorf("a click selected body %d, ship %d; the body moved to %g, %g", g.selected, g.ship, x, y)
	}
	click(at(to))
	if s := &w.Ships[0]; s.Trip == nil || s.Trip.Target != to || g.picking || g.current != navFleets || g.ship != 1 {
		t.Errorf("sent to %v, want %d; picking %v, screen %d, ship %d, notice %q", s.Trip, to, g.picking, g.current, g.ship, g.notice)
	}

	// Two ships, on the galaxy map.
	g.setShips([]sim.ShipID{2, 3})
	button("Pick on galaxy map")
	click(-1, -1)
	gm.cam.X, gm.cam.Y, gm.cam.Zoom = w.Systems[near].X, w.Systems[near].Y, 0.001
	double(gm.cam.CX, gm.cam.CY)
	for i := 1; i < 3; i++ {
		if s := &w.Ships[i]; s.Trip == nil || w.SystemOf(s.Trip.Target) != near {
			t.Errorf("%s was not sent to %s: %q", s.Name, w.Systems[near].Name, g.notice)
		}
	}
	if g.picking || g.current != navFleets {
		t.Errorf("picking %v on screen %d", g.picking, g.current)
	}

	// Its own system opens for a body to pick.
	g.setShips([]sim.ShipID{4})
	g.pickOn(navGalaxy, home)
	g.pickSystem(home)
	if !g.picking || g.current != navSystem || g.system != home || w.Ships[3].Trip != nil {
		t.Errorf("own system: picking %v on screen %d", g.picking, g.current)
	}

	// Leaving the maps ends it.
	g.current = navEconomy
	if g.checkPicking(); g.picking {
		t.Error("still picking on F4")
	}
}
