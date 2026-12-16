package sim

import "testing"

func TestRenameBody(t *testing.T) {
	w := solarWorld()
	w.Systems = []System{{Name: "Sol", Generated: true, FirstBody: 0, NumBodies: 3}}
	if err := applyNow(w, RenameBody{Body: 2, Name: "  Barsoom "}); err != nil || w.Bodies[2].Name != "Barsoom" {
		t.Fatalf("rename: %v, name %q", err, w.Bodies[2].Name)
	}
	if err := applyNow(w, RenameBody{Body: 2, Name: "barsoom"}); err != nil {
		t.Errorf("changing only the case refused: %v", err)
	}
	for _, bad := range []string{"", "  ", "terra", "sol", "This name is far longer than forty characters"} {
		if applyNow(w, RenameBody{Body: 2, Name: bad}) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if applyNow(w, RenameBody{Body: 2, Name: w.Bodies[1].Name}) == nil {
		t.Error("accepted another body's name")
	}
	if err := applyNow(w, RenameBody{Body: 0, Name: "Helios"}); err != nil || w.Systems[0].Name != "Helios" {
		t.Errorf("renaming the star: %v, system %q", err, w.Systems[0].Name)
	}
	seen := map[string]bool{}
	for range 20 {
		if err := applyNow(w, RenameBody{Body: 2, Random: true}); err != nil {
			t.Fatal(err)
		}
		n := w.Bodies[2].Name
		if len(n) < 4 || n[0] < 'A' || n[0] > 'Z' {
			t.Errorf("random name %q", n)
		}
		seen[n] = true
	}
	if len(seen) < 10 {
		t.Errorf("only %d different random names in 20 rolls", len(seen))
	}
}

func TestRenameColony(t *testing.T) {
	w := marsColony(t, Manual)
	home, mars := w.Colonies[0].Name, ColonyID(1)
	if err := applyNow(w, RenameColony{Colony: mars, Name: "Port Lowell"}); err != nil || w.Colonies[mars].Name != "Port Lowell" {
		t.Fatalf("rename: %v, name %q", err, w.Colonies[mars].Name)
	}
	if err := applyNow(w, RenameColony{Colony: mars, Name: w.Bodies[w.Colonies[mars].Body].Name}); err != nil {
		t.Errorf("the body's own name refused: %v", err)
	}
	for _, bad := range []string{"", home, "This name is far longer than forty characters"} {
		if applyNow(w, RenameColony{Colony: mars, Name: bad}) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if err := applyNow(w, RenameColony{Colony: mars, Random: true}); err != nil || w.Colonies[mars].Name == "" {
		t.Errorf("random: %v", err)
	}
	w.Colonies[mars].Owner = 1
	if applyNow(w, RenameColony{Colony: mars, Name: "Taken over"}) == nil {
		t.Error("renamed an alien colony")
	}
}
