package game

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestCausesText(t *testing.T) {
	got := causesText([]sim.Cause{{Name: "a", Value: 3}, {Name: "none", Value: 0.2}, {Name: "b", Value: -10}, {Name: "c", Value: 80}, {Name: "d", Value: -9}})
	if want := "++ c\n−− b\n− d\n+ a"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// No text on the screens and no event has a number for stability or loyalty
// (decision, human): no string in the code puts one next to these words.
func TestNoPoliticalNumbers(t *testing.T) {
	num := `[+−-]?(\d|%[+.0-9]*[dfgv])`
	bad := regexp.MustCompile(`(?i)\b(stability|loyalty)\b[^.;,\n]{0,12}` + num + `|` + num + `[\d.]*%? (points? )?(of )?(more )?(stability|loyalty|stable|loyal)\b`)
	for _, s := range []string{"stability 20", "Loyalty: %.0f", "+5 stability", "5 points more stable"} {
		if !bad.MatchString(s) {
			t.Errorf("the test misses %q", s)
		}
	}
	files, _ := filepath.Glob("*.go")
	simFiles, _ := filepath.Glob("../sim/*.go")
	n := 0
	for _, f := range append(files, simFiles...) {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		tree, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(node ast.Node) bool {
			if l, ok := node.(*ast.BasicLit); ok && l.Kind == token.STRING {
				n++
				if s, _ := strconv.Unquote(l.Value); bad.MatchString(s) {
					t.Errorf("%v: %q", fset.Position(l.Pos()), bad.FindString(s))
				}
			}
			return true
		})
	}
	if n < 1000 {
		t.Errorf("only %d strings checked", n)
	}
}

// Low scores show as words and causes; F4 marks what the faction allows.
func TestWorldTexts(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navEconomy
	g.relayout()
	c := &g.world.Colonies[0]
	c.Faction, c.Stability = sim.Militarists, 5
	its, _, _ := g.screens[navEconomy].(*economyScreen).items(c)
	texts, marks := "", 0
	for _, it := range its {
		texts += it.text + "\n"
		if it.slider && (it.lo > 0 || it.hi < 1) {
			marks++
		}
	}
	for _, want := range []string{"Stability: anarchy\n", "Loyalty: devoted\n", "In power: militarists\n"} {
		if !strings.Contains(texts, want) {
			t.Errorf("F4 lacks %q", want)
		}
	}
	if marks != 1 {
		t.Errorf("%d sliders with limits under militarists, want that of indulgences", marks)
	}
}

// An order that gives up the last relay of a system with people asks first.
func TestConfirmLastRelay(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	w := g.world
	far := sim.SystemID(1)
	if err := w.EnsureSystem(far); err != nil {
		t.Fatal(err)
	}
	body := w.Systems[far].FirstBody
	id := sim.ColonyID(len(w.Colonies))
	w.Colonies = append(w.Colonies, sim.Colony{ID: id, Name: "Outpost", Body: body, Pops: []sim.Pop{{Species: "human", Size: 1e6}}})
	w.Colonies[id].Facilities[sim.Relay], w.Colonies[id].Facilities[sim.Shipyard] = true, true

	g.order(sim.TearDown{Colony: id, Type: sim.Shipyard})
	if g.overlay != nil || w.Colonies[id].Has(sim.Shipyard) {
		t.Error("asked before tearing down a shipyard")
	}
	g.order(sim.TearDown{Colony: id, Type: sim.Relay})
	m, ok := g.overlay.(*menu)
	if !ok || !strings.Contains(m.title, "Outpost") || !w.Colonies[id].Has(sim.Relay) {
		t.Fatal("did not ask before the last relay is torn down")
	}
	m.items[1].do() // no
	if g.overlay != nil || !w.Colonies[id].Has(sim.Relay) {
		t.Error("no was not taken for an answer")
	}
	g.order(sim.TearDown{Colony: id, Type: sim.Relay})
	g.overlay.(*menu).items[0].do()
	if g.overlay != nil || w.Colonies[id].Has(sim.Relay) {
		t.Error("yes did not tear down the relay")
	}
}

func TestWhyLeft(t *testing.T) {
	w := &sim.World{Colonies: []sim.Colony{{ID: 0, Name: "Ares", Owner: 1}, {ID: 1, Name: "Terra"}}}
	for _, tt := range []struct {
		p    sim.Polity
		want string
	}{
		{sim.Polity{Rebelled: true}, "declared independence in year"},
		{sim.Polity{LostContact: true}, "left when contact was lost"},
		{sim.Polity{}, "was granted independence"},
	} {
		tt.p.ID, tt.p.Level, tt.p.Left = 1, -1, 5*sim.Year
		lines := strings.Join(polityLines(w, &tt.p), "\n")
		if !strings.Contains(lines, tt.want) || !strings.Contains(lines, "Worlds: Ares") || strings.Contains(lines, "Terra") {
			t.Errorf("%q lacks %q", lines, tt.want)
		}
	}
}
