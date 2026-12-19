package game

import (
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestFollows(t *testing.T) {
	w := treeWorld()
	tests := []struct {
		name   string
		system sim.SystemID
		sel    sim.BodyID
		want   bool
	}{
		{"nothing selected", 0, sim.NoBody, false},
		{"planet in shown system", 0, 1, true},
		{"moon", 0, 2, true},
		{"star", 0, 0, true},
		{"belt", 0, 4, true},
		{"body in another system", 0, 6, false},
		{"other system shown", 2, 6, true},
	}
	for _, tt := range tests {
		if got := follows(w, tt.system, tt.sel); got != tt.want {
			t.Errorf("%s: follows(%d, %d) = %v, want %v", tt.name, tt.system, tt.sel, got, tt.want)
		}
	}
}
