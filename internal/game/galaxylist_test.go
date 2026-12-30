package game

import (
	"slices"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// treeWorld is a small world for bodyTree: Sol (home, explored), Far
// (detected, unexplored), Near (explored) and Hidden (not detected).
func treeWorld() *sim.World {
	w := &sim.World{Home: 1}
	w.Systems = []sim.System{
		{ID: 0, Name: "Sol", Detected: true, Visited: true, Generated: true, FirstBody: 0, NumBodies: 5},
		{ID: 1, Name: "Far", X: 10, Detected: true},
		{ID: 2, Name: "Near", X: 5, Detected: true, Visited: true, Generated: true, FirstBody: 5, NumBodies: 2},
		{ID: 3, Name: "Hidden", X: 1},
	}
	w.Bodies = []sim.Body{
		{ID: 0, Name: "Sun", Kind: sim.KindStar, Parent: sim.NoBody, Star: &sim.Star{}},
		{ID: 1, Name: "Terra", Kind: sim.KindRocky, Parent: 0, Habitability: 80, Richness: 1},
		{ID: 2, Name: "Luna", Kind: sim.KindRocky, Parent: 1, Richness: 0.4},
		{ID: 3, Name: "Jove", Kind: sim.KindGasGiant, Parent: 0},
		{ID: 4, Name: "Belt", Kind: sim.KindAsteroidBelt, Parent: 0, Richness: 0.4},
		{ID: 5, Name: "Nstar", Kind: sim.KindStar, Parent: sim.NoBody, System: 2, Star: &sim.Star{}},
		{ID: 6, Name: "Npl", Kind: sim.KindRocky, Parent: 5, System: 2, Habitability: 55, Richness: 0.8},
	}
	lv := []sim.SurveyLevel{sim.Observed, sim.LandedSurvey, sim.OrbitalSurvey, sim.Observed, sim.Observed, sim.Observed, sim.OrbitalSurvey}
	w.Polities = []sim.Polity{{ID: 1, Contact: sim.Found}, {ID: 2}}
	w.Colonies = []sim.Colony{{ID: 0, Body: 1}, {ID: 1, Body: 3, Type: sim.StandardHabitat}, {ID: 2, Body: 6, Owner: 1}, {ID: 3, Body: 1, Owner: 1},
		{ID: 4, Body: 2, Owner: 2}, {ID: 5, Body: 4, Owner: -1}} // the last two unknown and gone
	for _, l := range lv {
		w.Surveys = append(w.Surveys, sim.Survey{Level: l})
	}
	return w
}

func TestBodyTree(t *testing.T) {
	w := treeWorld()
	tests := []struct {
		name      string
		f         listFilter
		collapsed map[sim.SystemID]bool
		want      []string
	}{
		{"no filter", listFilter{}, nil, []string{"Sol", "Sun", "Terra", "Luna", "Jove", "Belt", "Near", "Nstar", "Npl", "Far"}},
		{"collapsed", listFilter{}, map[sim.SystemID]bool{0: true}, []string{"Sol", "Near", "Nstar", "Npl", "Far"}},
		{"unsurveyed", listFilter{survey: 1}, nil, []string{"Sol", "Sun", "Jove", "Belt"}},
		{"orbital only", listFilter{survey: 2}, nil, []string{"Sol", "Sun", "Terra", "Luna", "Near", "Nstar", "Npl"}},
		{"orbital or landed", listFilter{survey: 3}, nil, []string{"Sol", "Sun", "Terra", "Luna", "Near", "Nstar", "Npl"}},
		{"landed", listFilter{survey: 4}, nil, []string{"Sol", "Sun", "Terra"}},
		{"habitability 1", listFilter{hab: 3}, nil, []string{"Sol", "Sun", "Terra", "Near", "Nstar", "Npl"}},
		{"unimprovable 0", listFilter{hab: 1}, nil, []string{"Sol", "Sun", "Terra", "Luna", "Jove", "Belt"}},
		{"improvable 0", listFilter{hab: 2}, nil, nil},
		{"no colonies", listFilter{colony: 1}, nil, []string{"Sol", "Sun", "Terra", "Luna", "Belt"}},
		{"any colony", listFilter{colony: 2}, nil, []string{"Sol", "Sun", "Terra", "Jove", "Near", "Nstar", "Npl"}},
		{"our colonies", listFilter{colony: 3}, nil, []string{"Sol", "Sun", "Terra", "Jove"}},
		{"colony and richness", listFilter{colony: 2, rich: 1}, nil, []string{"Sol", "Sun", "Terra", "Jove", "Near", "Nstar", "Npl"}},
		{"richness 0.5, giant and belt unsurveyed", listFilter{rich: 1}, nil, []string{"Sol", "Sun", "Terra", "Jove", "Belt", "Near", "Nstar", "Npl"}},
		{"richness 0.9", listFilter{rich: 2}, nil, []string{"Sol", "Sun", "Terra", "Belt"}},
		{"collapsed with filter", listFilter{rich: 2}, map[sim.SystemID]bool{0: true}, []string{"Sol"}},
		{"no match", listFilter{survey: 4, text: "npl"}, nil, nil},
		{"text body", listFilter{text: " LUNA "}, nil, []string{"Sol", "Sun", "Terra", "Luna"}},
		{"text system", listFilter{text: "near"}, nil, []string{"Near", "Nstar", "Npl"}},
		{"text unexplored", listFilter{text: "far"}, nil, []string{"Far"}},
		{"text and filter", listFilter{text: "far", hab: 1}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, r := range bodyTree(w, tt.f, tt.collapsed) {
				if r.body == sim.NoBody {
					got = append(got, w.Systems[r.sys].Name)
				} else {
					got = append(got, w.Bodies[r.body].Name)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// Parents shown only for a matching moon are marked as not matching.
func TestBodyTreeMatch(t *testing.T) {
	w := treeWorld()
	for _, r := range bodyTree(w, listFilter{text: "luna"}, nil) {
		if want := r.body == sim.NoBody || r.body == 2; r.match != want {
			t.Errorf("row %v %v: match %v, want %v", r.sys, r.body, r.match, want)
		}
	}
}

func TestBodyCells(t *testing.T) {
	w := treeWorld()
	tests := []struct {
		id   sim.BodyID
		want []string
	}{
		{1, []string{"      Terra", "rocky", "landed survey", "80", "1.00"}},
		{3, []string{"      Jove", "gas giant", "observed", "0", "0.50?"}},
	}
	for _, tt := range tests {
		if got := bodyCells(w, tt.id, 2); !slices.Equal(got, tt.want) {
			t.Errorf("body %d: got %q, want %q", tt.id, got, tt.want)
		}
	}
	w.Surveys[3].Level = sim.OrbitalSurvey
	if got := bodyCells(w, 3, 0)[4]; got != "0.00" {
		t.Errorf("surveyed Jove richness %q, want its own", got)
	}
}

// The filters cycle through their choices, all of which fit their buttons, and
// the list follows at once.
func TestListFilters(t *testing.T) {
	for _, sz := range layoutSizes {
		g := testGame(t, sz.w, sz.h, sz.scale)
		g.current = navGalaxy
		g.relayout()
		m := g.screens[navGalaxy].(*galaxyMap)
		m.list = true
		g.updates = 1
		update := func() {
			t.Helper()
			if err := m.Update(); err != nil {
				t.Fatal(err)
			}
		}
		update()
		all := len(m.rows)
		for i, n := range []int{len(surveyFilters), len(habFilters), len(richFilters), len(colonyFilters)} {
			for k := range n {
				its := m.listItems()
				_, text, header, _ := m.listLayout()
				checkLayout(t, sz.name, append(its, item{r: text}, item{r: header}), g.frame.main)
				it := its[i+1]
				if it.on != (k > 0) {
					t.Errorf("%q: on is %v", it.text, it.on)
				}
				if sz.w >= 1280 && g.fitText(it) != it.text {
					t.Errorf("%s: %q is cut", sz.name, it.text)
				}
				update()
				if want := len(bodyTree(g.world, m.filter, nil)); len(m.rows) != want {
					t.Errorf("%q: %d rows, want %d", it.text, len(m.rows), want)
				}
				it.do()
			}
			if m.filter != (listFilter{}) {
				t.Errorf("filter %d does not come back to any: %+v", i, m.filter)
			}
		}
		if update(); len(m.rows) != all {
			t.Errorf("%d rows in the end, %d before", len(m.rows), all)
		}
	}
}
