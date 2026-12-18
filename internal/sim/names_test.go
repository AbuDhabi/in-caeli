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

func TestRenameColonyBody(t *testing.T) {
	w := marsColony(t, Manual)
	mars := &w.Colonies[1]
	if err := applyNow(w, RenameBody{Body: mars.Body, Name: "Barsoom"}); err != nil || mars.Name != "Barsoom" {
		t.Errorf("rename: %v, colony name %q", err, mars.Name)
	}
}

func TestRenameDefaultChildren(t *testing.T) {
	w := &World{
		Bodies: []Body{
			{ID: 0, Name: "Gliese 1234", Kind: KindStar, Parent: NoBody},
			{ID: 1, Name: "Gliese 1234 b", Kind: KindRocky, Parent: 0},
			{ID: 2, Name: "Gliese 1234 b I", Kind: KindRocky, Parent: 1},
			{ID: 3, Name: "Gliese 1234 asteroid belt", Kind: KindAsteroidBelt, Parent: 0},
			{ID: 4, Name: "Gliese 1234 B", Kind: KindStar, Parent: 0},
			{ID: 5, Name: "Homestead", Kind: KindRocky, Parent: 0},
			{ID: 6, Name: "Gliese 1234 c", Kind: KindRocky, Parent: 0},
			{ID: 7, Name: "Other c", Kind: KindRocky, Parent: NoBody},
		},
		Systems: []System{{Name: "Gliese 1234", Generated: true, FirstBody: 0, NumBodies: 7}},
	}
	err := applyNow(w, RenameBody{Body: 0, Name: "Newname"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"Newname",
		"Newname b",
		"Newname b I",
		"Newname asteroid belt",
		"Newname B",
		"Homestead",
		"Newname c",
		"Other c",
	}
	for i, wantName := range want {
		if got := w.Bodies[i].Name; got != wantName {
			t.Errorf("body %d: got %q, want %q", i, got, wantName)
		}
	}
	if w.Systems[0].Name != "Newname" {
		t.Errorf("system name: got %q, want %q", w.Systems[0].Name, "Newname")
	}

	w.Bodies[7].Name = "Renamed c"
	err = applyNow(w, RenameBody{Body: 0, Name: "Renamed"})
	if err != nil {
		t.Fatal(err)
	}
	if got := w.Bodies[6].Name; got != "Newname c" {
		t.Errorf("body 6: got %q, want %q (\"Renamed c\" is taken)", got, "Newname c")
	}
	if got := w.Bodies[1].Name; got != "Renamed b" {
		t.Errorf("body 1: got %q, want %q", got, "Renamed b")
	}
}
