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
	dep := func(r sim.Resource) []sim.Deposit { return []sim.Deposit{{Resource: r, Amount: 1e6, Access: 1}} }
	w.Bodies = []sim.Body{
		{ID: 0, Name: "Sun", Kind: sim.KindStar, Parent: sim.NoBody, Star: &sim.Star{}},
		{ID: 1, Name: "Terra", Kind: sim.KindRocky, Parent: 0, Habitability: 80, Deposits: dep(sim.Metals)},
		{ID: 2, Name: "Luna", Kind: sim.KindRocky, Parent: 1, Deposits: dep(sim.Volatiles)},
		{ID: 3, Name: "Jove", Kind: sim.KindGasGiant, Parent: 0},
		{ID: 4, Name: "Belt", Kind: sim.KindAsteroidBelt, Parent: 0, Deposits: dep(sim.Metals)},
		{ID: 5, Name: "Nstar", Kind: sim.KindStar, Parent: sim.NoBody, System: 2, Star: &sim.Star{}},
		{ID: 6, Name: "Npl", Kind: sim.KindRocky, Parent: 5, System: 2, Habitability: 55, Deposits: dep(sim.Fissiles)},
	}
	lv := []sim.SurveyLevel{sim.Observed, sim.LandedSurvey, sim.OrbitalSurvey, sim.Observed, sim.Observed, sim.Observed, sim.OrbitalSurvey}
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
		{"unsurveyed", listFilter{survey: 1}, nil, []string{"Sol", "Sun", "Jove", "Belt", "Near", "Nstar"}},
		{"orbital+", listFilter{survey: 2}, nil, []string{"Sol", "Sun", "Terra", "Luna", "Near", "Nstar", "Npl"}},
		{"landed", listFilter{survey: 3}, nil, []string{"Sol", "Sun", "Terra"}},
		{"settleable", listFilter{hab: 2}, nil, []string{"Sol", "Sun", "Terra", "Near", "Nstar", "Npl"}},
		{"known deposit", listFilter{deposit: 1}, nil, []string{"Sol", "Sun", "Terra", "Luna", "Near", "Nstar", "Npl"}},
		{"metals, belt unsurveyed", listFilter{deposit: 2 + int(sim.Metals)}, nil, []string{"Sol", "Sun", "Terra"}},
		{"collapsed with filter", listFilter{deposit: 2 + int(sim.Metals)}, map[sim.SystemID]bool{0: true}, []string{"Sol"}},
		{"no match", listFilter{deposit: 2 + int(sim.Biomass)}, nil, nil},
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
		{1, []string{"      Terra", "rocky", "landed survey", "80", "metals"}},
		{3, []string{"      Jove", "gas giant", "observed", "0", "?"}},
	}
	for _, tt := range tests {
		if got := bodyCells(w, tt.id, 2); !slices.Equal(got, tt.want) {
			t.Errorf("body %d: got %q, want %q", tt.id, got, tt.want)
		}
	}
	w.Surveys[3].Level = sim.OrbitalSurvey
	if got := bodyCells(w, 3, 0)[4]; got != "none" {
		t.Errorf("surveyed Jove deposits %q, want none", got)
	}
}
