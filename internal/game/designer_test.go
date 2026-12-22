package game

import (
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestSetPart(t *testing.T) {
	var d sim.ShipClass
	setPart(&d, sim.CompHull, 2)
	setPart(&d, sim.CompTank, 1)
	setPart(&d, sim.CompHull, 3)
	if len(d.Parts) != 2 || d.Parts[0].Count != 3 {
		t.Fatalf("parts %v", d.Parts)
	}
	setPart(&d, sim.CompHull, 0)
	setPart(&d, sim.CompCargo, -1)
	if len(d.Parts) != 1 || d.Parts[0].Component != sim.CompTank {
		t.Errorf("parts after removing %v", d.Parts)
	}
}

func TestClassLines(t *testing.T) {
	cl := sim.StartingClasses()[1] // Mule freighter
	ls := strings.Join(classLines(&sim.World{}, &cl), "\n")
	for _, want := range []string{"Dry mass", "Delta-v", "Crew", "Cargo       400 t", "Build time"} {
		if !strings.Contains(ls, want) {
			t.Errorf("no %q in\n%s", want, ls)
		}
	}
}
