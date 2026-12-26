package game

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// TestWrapDetails checks how details lines wrap to the panel width.
func TestWrapDetails(t *testing.T) {
	tests := []struct {
		name string
		s    string
		cols int
		want []string
	}{
		{
			name: "short line kept as is",
			s:    "Stock       gold, 3.4 Gt",
			cols: 30,
			want: []string{"Stock       gold, 3.4 Gt"},
		},
		{
			name: "label value line wraps under value after a comma",
			s:    "Stock       rare elements, 1.2 Gt, access 2",
			cols: 30,
			want: []string{
				"Stock       rare elements,",
				"            1.2 Gt, access 2",
			},
		},
		{
			name: "no comma break that leaves the line under half full",
			s:    "  thick air, 1.5 atm and some more problems",
			cols: 30,
			want: []string{
				"  thick air, 1.5 atm and some",
				"    more problems",
			},
		},
		{
			name: "indented line wraps with four spaces",
			s:    "  long problem text here that wraps",
			cols: 20,
			want: []string{
				"  long problem text",
				"    here that wraps",
			},
		},
		{
			name: "multibyte runes counted not bytes",
			s:    "Mass        1.5 M⊕ and more words",
			cols: 27,
			want: []string{
				"Mass        1.5 M⊕ and more",
				"            words",
			},
		},
		{
			name: "word longer than cols left whole",
			s:    "Supercalifragilisticexpialidocious",
			cols: 10,
			want: []string{"Supercalifragilisticexpialidocious"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapDetails(tt.s, tt.cols)
			if !slices.Equal(got, tt.want) {
				t.Errorf("wrapDetails(%q, %d) = %q, want %q", tt.s, tt.cols, got, tt.want)
			}
		})
	}
}

func TestBodyDetailsColony(t *testing.T) {
	w := setup{Seed: 7, Empire: "Test"}.newWorld()
	c := &w.Colonies[0]
	s := bodyDetails(w, c.Body)
	for _, want := range []string{"Colony      yours", "Population  " + formatPeople(c.Population()), fmt.Sprintf("Facilities  %d", c.FacilityCount())} {
		if !strings.Contains(s, want) {
			t.Errorf("home body details lack %q:\n%s", want, s)
		}
	}
	if s := bodyDetails(w, w.Bodies[c.Body].Parent); strings.Contains(s, "Colony") {
		t.Errorf("parent body has colony lines:\n%s", s)
	}
}

// The first line names the kind of a body without saying "planet" twice.
func TestBodyKindLine(t *testing.T) {
	w := testGame(t, 1280, 720, 1).world
	for kind, want := range map[sim.BodyKind]string{
		sim.KindRocky: "rocky planet", sim.KindDwarfPlanet: "dwarf planet", sim.KindGasGiant: "gas giant",
	} {
		w.Bodies[w.Home].Kind = kind
		if s := bodyDetails(w, w.Home); !slices.Contains(strings.Split(s, "\n"), want) {
			t.Errorf("no line %q in\n%s", want, s)
		}
	}
}
