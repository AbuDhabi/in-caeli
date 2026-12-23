package game

import (
	"slices"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/gen"
	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

func TestStepColony(t *testing.T) {
	own := []sim.ColonyID{0, 2, 5}
	tests := []struct {
		name   string
		own    []sim.ColonyID
		cur    sim.ColonyID
		step   int
		want   sim.ColonyID
		wantOK bool
	}{
		{"next", own, 2, 1, 5, true},
		{"previous", own, 2, -1, 0, true},
		{"next wraps", own, 5, 1, 0, true},
		{"previous wraps", own, 0, -1, 5, true},
		{"no colony, next is first", own, -1, 1, 0, true},
		{"no colony, previous is last", own, -1, -1, 5, true},
		{"not the player's, next is first", own, 3, 1, 0, true},
		{"one colony", []sim.ColonyID{4}, 4, 1, 4, true},
		{"none", nil, -1, 1, 0, false},
	}
	for _, tt := range tests {
		got, ok := stepColony(tt.own, tt.cur, tt.step)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("%s: got %d, %v; want %d, %v", tt.name, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestClicks(t *testing.T) {
	type click struct {
		key  any
		at   uint64
		want bool
	}
	tests := []struct {
		name   string
		clicks []click
	}{
		{"same key in time", []click{{1, 100, false}, {1, 100 + doubleClickUpdates, true}}},
		{"too slow", []click{{1, 100, false}, {1, 101 + doubleClickUpdates, false}}},
		{"other key", []click{{1, 100, false}, {2, 105, false}, {2, 110, true}}},
		{"triple click is one double", []click{{1, 100, false}, {1, 105, true}, {1, 110, false}, {1, 115, true}}},
		{"first click at update 0", []click{{sim.ColonyID(0), 0, false}}},
	}
	for _, tt := range tests {
		var c clicks
		for i, k := range tt.clicks {
			if got := c.click(k.key, k.at); got != k.want {
				t.Errorf("%s: click %d: got %v, want %v", tt.name, i, got, k.want)
			}
		}
	}
}

// A click on Rename opens the name box and keeps it open.
func TestClickRename(t *testing.T) {
	g := &Game{scale: 1, frame: layoutFrame(1280, 720, 1), world: gen.NewWorld(1, gen.DefaultOptions())}
	fonts, err := ui.LoadFonts()
	if err != nil {
		t.Fatal(err)
	}
	g.p = ui.Painter{Fonts: fonts, Scale: 1}
	g.selected = g.world.Systems[g.world.HomeSystem()].FirstBody
	its := g.renameItems()
	i := slices.IndexFunc(its, func(it item) bool { return it.text == "Rename" })
	if i < 0 {
		t.Fatal("no Rename button")
	}
	r := its[i].r
	g.in = ui.Input{X: r.X + r.W/2, Y: r.Y + r.H/2, Pressed: true}
	g.updateRename()
	if g.renaming != any(g.selected) || !g.nameShown {
		t.Fatalf("after the click: renaming %v, name shown %v", g.renaming, g.nameShown)
	}
	g.in.Pressed, g.nameShown = false, false
	g.updates++
	g.updateRename()
	if !g.typing || !g.nameShown || g.newName != g.world.Bodies[g.selected].Name {
		t.Errorf("next Update: typing %v, name shown %v, text %q", g.typing, g.nameShown, g.newName)
	}
}
