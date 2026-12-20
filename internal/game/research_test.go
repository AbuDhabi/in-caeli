package game

import (
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// fieldTechCount returns the number of technologies of field f.
func fieldTechCount(f sim.Field) int {
	n := 0
	for _, t := range sim.Techs {
		if t.Field == f {
			n++
		}
	}
	return n
}

func TestTechColumn(t *testing.T) {
	allPhysics, allEngineering := map[sim.TechID]bool{}, map[sim.TechID]bool{}
	for _, tt := range sim.Techs {
		if tt.Field == sim.Physics {
			allPhysics[tt.ID] = true
		} else if tt.Field == sim.Engineering {
			allEngineering[tt.ID] = true
		}
	}
	tests := []struct {
		name                             string
		field                            sim.Field
		known                            map[sim.TechID]bool
		wantHeads, wantFilled, wantEmpty int
		wantOnlyFilled                   sim.TechID // a filled row with exactly this id, or -1
	}{
		{"nothing known", sim.Physics, nil, 0, 0, fieldTechCount(sim.Physics), -1},
		{"nothing known 2", sim.Engineering, nil, 0, 0, fieldTechCount(sim.Engineering), -1},
		{"everything known", sim.Physics, allPhysics, len(sim.SubAreas[sim.Physics]), fieldTechCount(sim.Physics), 0, -1},
		{"everything known 2", sim.Engineering, allEngineering, len(sim.SubAreas[sim.Engineering]), fieldTechCount(sim.Engineering), 0, -1},
		{"one known", sim.Physics, map[sim.TechID]bool{sim.TechFusionReactor: true}, 1, 1, fieldTechCount(sim.Physics) - 1, sim.TechFusionReactor},
		{"one known 2", sim.Engineering, map[sim.TechID]bool{sim.TechOrbitalAssembly: true}, 1, 1, fieldTechCount(sim.Engineering) - 1, sim.TechOrbitalAssembly},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := techColumn(tt.field, func(id sim.TechID) bool { return tt.known[id] })
			var heads, filled, empty int
			head := ""
			for i, row := range rows {
				switch {
				case row.head != "":
					heads++
					head = row.head
				case row.empty:
					empty++
				default:
					filled++
					tech := &sim.Techs[row.id]
					if tech.Field != tt.field {
						t.Errorf("row %d: tech %v is in field %v, not %v", i, row.id, tech.Field, tt.field)
					}
					if head == "" || tech.SubArea != head {
						t.Errorf("row %d: tech %v (sub-area %q) has no matching heading above it (head %q)", i, row.id, tech.SubArea, head)
					}
					if tt.wantOnlyFilled >= 0 && row.id != tt.wantOnlyFilled {
						t.Errorf("row %d: filled with %v, want %v", i, row.id, tt.wantOnlyFilled)
					}
				}
			}
			if heads != tt.wantHeads || filled != tt.wantFilled || empty != tt.wantEmpty {
				t.Errorf("got %d headings, %d filled, %d empty rows; want %d, %d, %d", heads, filled, empty, tt.wantHeads, tt.wantFilled, tt.wantEmpty)
			}
		})
	}
}
