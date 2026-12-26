package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestPickShips(t *testing.T) {
	order := []sim.ShipID{1, 2, 3, 4, 5}
	for _, tt := range []struct {
		name        string
		sel         []sim.ShipID
		anchor, id  sim.ShipID
		ctrl, shift bool
		want        []sim.ShipID
	}{
		{"plain click", []sim.ShipID{1, 2}, 2, 4, false, false, []sim.ShipID{4}},
		{"ctrl adds", []sim.ShipID{1}, 1, 3, true, false, []sim.ShipID{1, 3}},
		{"ctrl removes", []sim.ShipID{1, 3, 4}, 4, 3, true, false, []sim.ShipID{1, 4}},
		{"shift range", []sim.ShipID{2}, 2, 4, false, true, []sim.ShipID{2, 3, 4}},
		{"shift range upward ends at the click", []sim.ShipID{4}, 4, 2, false, true, []sim.ShipID{4, 3, 2}},
		{"shift without anchor", nil, 0, 3, false, true, []sim.ShipID{3}},
	} {
		if got := pickShips(order, tt.sel, tt.anchor, tt.id, tt.ctrl, tt.shift); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestShipsInBox(t *testing.T) {
	vs := []shipView{{id: 1, x: 10, y: 10}, {id: 2, x: 50, y: 20}, {id: 3, x: 30, y: 80}}
	if got := shipsInBox(vs, 60, 0, 0, 40); !slices.Equal(got, []sim.ShipID{1, 2}) {
		t.Errorf("got %v, want [1 2]", got)
	}
}

// A fleet is one row until it is opened; a click selects all its ships, and
// they carry out an order together or not at all.
func TestFleets(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	w, s := g.world, g.screens[navFleets].(*fleetsScreen)
	list := func() []item {
		l := g.rowsIn(g.frame.main)
		return l.its[s.shipsColumn(l):]
	}
	press := func(its []item, text string) {
		t.Helper()
		i := slices.IndexFunc(its, func(it item) bool { return strings.HasPrefix(it.text, text) })
		if i < 0 {
			t.Fatalf("no button %q", text)
		}
		if its[i].do != nil {
			its[i].do()
		} else if err := w.Apply(its[i].cmd); err != nil {
			t.Fatal(err)
		}
	}
	orders := func() []item {
		l := g.rowsIn(g.frame.main)
		s.ordersColumn(l)
		return l.its
	}
	loose := len(list())
	g.setShips([]sim.ShipID{5, 7, 9})
	press(orders(), "Form a new fleet")
	its := list()
	if len(its) != loose-3+2 || its[0].text != "Fleet 1 (3) at "+w.Bodies[w.Home].Name || !its[0].on || its[1].text != "show" {
		t.Fatalf("%d rows instead of %d, first %+v", len(its), loose, its[0])
	}
	press(its, "show")
	if its = list(); len(its) != loose+2 || its[1].text != "hide" || !its[2].on {
		t.Errorf("open: %d rows, want %d", len(its), loose+2)
	}
	if got := shipOrder(w)[:4]; !slices.Equal(got, []sim.ShipID{5, 7, 9, 1}) {
		t.Errorf("order %v", got)
	}
	g.setShips([]sim.ShipID{1})
	press(its, "Fleet 1")
	if got := g.selectedShips(); !slices.Equal(got, []sim.ShipID{5, 7, 9}) {
		t.Errorf("selected %v", got)
	}

	// Two liners with room and a warship: refused for the fleet, with a word
	// why, but the liners alone can.
	for _, id := range g.selectedShips() {
		sh := w.Ship(id)
		sh.Stats.Colonists, sh.Stats.Passengers, sh.Colonists = 0, 100, 0
	}
	w.Ship(9).Stats.Passengers = 0
	press(orders(), "Load 200 people")
	if w.Ship(5).Colonists != 0 || !strings.HasPrefix(g.notice, "Fleet 1 refused: ") {
		t.Errorf("%d aboard, notice %q", w.Ship(5).Colonists, g.notice)
	}
	g.setShips([]sim.ShipID{5, 7})
	press(orders(), "Load 200 people")
	if w.Ship(5).Colonists != 100 || w.Ship(7).Colonists != 100 {
		t.Error("two ships of a fleet did not load on their own")
	}
	g.setShips([]sim.ShipID{5, 7, 9})
	press(orders(), "Disband Fleet 1")
	if len(list()) != loose {
		t.Error("the fleet is still listed")
	}
}
