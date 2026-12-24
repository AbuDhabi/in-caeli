package game

import (
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestAutopauseKinds(t *testing.T) {
	got := autopauseKinds(map[string]bool{"war": false, "life_support": true, "nonsense": true})
	if len(got) != 2 || got[sim.EventWar] || !got[sim.EventLifeSupport] {
		t.Errorf("got %v", got)
	}
}
