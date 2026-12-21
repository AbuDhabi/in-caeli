package game

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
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
		name                  string
		field                 sim.Field
		known                 map[sim.TechID]bool
		wantFilled, wantEmpty int
		wantOnlyFilled        sim.TechID // a filled row with exactly this id, or -1
	}{
		{"nothing known", sim.Physics, nil, 0, fieldTechCount(sim.Physics), -1},
		{"nothing known 2", sim.Engineering, nil, 0, fieldTechCount(sim.Engineering), -1},
		{"everything known", sim.Physics, allPhysics, fieldTechCount(sim.Physics), 0, -1},
		{"everything known 2", sim.Engineering, allEngineering, fieldTechCount(sim.Engineering), 0, -1},
		{"one known", sim.Physics, map[sim.TechID]bool{sim.TechFusionReactor: true}, 1, fieldTechCount(sim.Physics) - 1, sim.TechFusionReactor},
		{"one known 2", sim.Engineering, map[sim.TechID]bool{sim.TechOrbitalAssembly: true}, 1, fieldTechCount(sim.Engineering) - 1, sim.TechOrbitalAssembly},
		{"gap before a known one", sim.Physics, map[sim.TechID]bool{sim.TechAntimatterCatalysis: true}, 1, fieldTechCount(sim.Physics) - 1, sim.TechAntimatterCatalysis},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := techColumn(tt.field, func(id sim.TechID) bool { return tt.known[id] })
			var filled, empty int
			for i, row := range rows {
				switch {
				case row.empty:
					empty++
				default:
					filled++
					tech := &sim.Techs[row.id]
					if tech.Field != tt.field {
						t.Errorf("row %d: tech %v is in field %v, not %v", i, row.id, tech.Field, tt.field)
					}
					if tt.wantOnlyFilled >= 0 && row.id != tt.wantOnlyFilled {
						t.Errorf("row %d: filled with %v, want %v", i, row.id, tt.wantOnlyFilled)
					}
				}
			}
			for i, row := range rows {
				if row.id != sim.Lines[tt.field][i] {
					t.Errorf("row %d: %v, want line order %v", i, row.id, sim.Lines[tt.field][i])
				}
			}
			if filled != tt.wantFilled || empty != tt.wantEmpty {
				t.Errorf("got %d filled, %d empty rows; want %d, %d", filled, empty, tt.wantFilled, tt.wantEmpty)
			}
		})
	}
}

// TestTechIconCases checks that drawTechIcon has its own case for every
// technology, so none falls back to the plain grey circle.
func TestTechIconCases(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "techicons.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CaseClause); ok {
			for _, e := range c.List {
				if sel, ok := e.(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "Tech") {
					if cases[sel.Sel.Name] {
						t.Errorf("%s has two icon cases", sel.Sel.Name)
					}
					cases[sel.Sel.Name] = true
				}
			}
		}
		return true
	})
	if len(cases) != int(sim.NumTechs) {
		t.Errorf("%d icon cases, want one per technology (%d)", len(cases), sim.NumTechs)
	}
}
