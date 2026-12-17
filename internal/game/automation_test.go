package game

import (
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestEventTable(t *testing.T) {
	evs := []sim.Event{
		{Time: sim.Day, Kind: sim.EventShipArrived, Text: "first"},
		{Time: 400 * sim.Day, Kind: sim.EventShipArrived, Text: "second", Auto: true},
	}
	rows := eventTable(evs).Rows
	if len(rows) != 2 || rows[0][2] != "second (auto)" || rows[1][2] != "first" {
		t.Fatalf("rows %v", rows)
	}
	if rows[0][0] <= rows[1][0] {
		t.Errorf("dates %q and %q do not sort newest first as text", rows[0][0], rows[1][0])
	}
}
