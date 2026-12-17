package game

import (
	"slices"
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
