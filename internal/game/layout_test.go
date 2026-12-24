package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// testGame returns a game without a window on a w×h screen, with a colony
// that has and knows everything, two habitats next to it, and a few ships.
func testGame(t *testing.T, w, h, scale float64) *Game {
	t.Helper()
	fonts, err := ui.LoadFonts()
	if err != nil {
		t.Fatal(err)
	}
	g := &Game{scale: scale, w: int(w), h: int(h), selected: sim.NoBody}
	g.p = ui.Painter{Fonts: fonts, Scale: scale, Icons: make([]ui.Icon, numIcons)}
	g.startGame(setup{Seed: 7, Empire: "Test"}.newWorld())
	wd := g.world
	for i := range sim.NumTechs {
		wd.Research.Known[i] = true
	}
	c := wd.Colonies[0]
	for f := range sim.NumFacilityTypes {
		c.Facilities[f] = f%2 == 1 || f == sim.Processor
	}
	c.Allocation, c.Construction = sim.Advised, sim.Advised
	c.Proposals = []sim.BuildItem{{Type: sim.AutomatedLab}}
	c.Queue = []sim.BuildItem{{Type: sim.Refinery}, {Ship: true}, {Habitat: sim.StandardHabitat}}
	c.Uprising = &sim.Uprising{Source: sim.AutomatedLab, Machines: 1e6, Held: 0.2}
	wd.Colonies[0] = c
	for i := range 2 {
		o := sim.Colony{ID: sim.ColonyID(i + 1), Name: "A habitat with a rather long name", Body: c.Body, Type: sim.StandardHabitat, Pops: slices.Clone(c.Pops), Target: c.Target, Share: c.Share}
		wd.Colonies = append(wd.Colonies, o)
	}
	for i := range 40 {
		cl := &wd.Classes[i%len(wd.Classes)]
		wd.Ships = append(wd.Ships, sim.Ship{ID: sim.ShipID(i + 1), Name: cl.Name + " 1", Class: cl.Name, Stats: cl.Stats(), Body: c.Body, Crew: 5, Manual: true})
	}
	wd.NextShip = 40
	g.selected = c.Body
	return g
}

// checkLayout reports items outside area and items that overlap.
func checkLayout(t *testing.T, name string, its []item, area ui.Rect) {
	t.Helper()
	const eps = 0.01
	for i, a := range its {
		if a.r.X < area.X-eps || a.r.Y < area.Y-eps || a.r.X+a.r.W > area.X+area.W+eps || a.r.Y+a.r.H > area.Y+area.H+eps || a.r.W <= 0 {
			t.Errorf("%s: %q at %v is outside %v", name, a.text, a.r, area)
		}
		for _, b := range its[i+1:] {
			if a.r.X+a.r.W > b.r.X+eps && b.r.X+b.r.W > a.r.X+eps && a.r.Y+a.r.H > b.r.Y+eps && b.r.Y+b.r.H > a.r.Y+eps {
				t.Errorf("%s: %q at %v overlaps %q at %v", name, a.text, a.r, b.text, b.r)
			}
		}
	}
}

var layoutSizes = []struct {
	name        string
	w, h, scale float64
}{{"small", 800, 600, 1}, {"default", 1280, 720, 1}, {"HD, scaled", 1920, 1080, 1.5}, {"4K", 3840, 2160, 2}}

// The management screens keep their items apart and inside the main view,
// however far they are scrolled.
func TestScreenLayouts(t *testing.T) {
	for _, sz := range layoutSizes {
		g := testGame(t, sz.w, sz.h, sz.scale)
		for screen, name := range map[int]string{navEconomy: "F4", navFleets: "F7", navAutomation: "F9"} {
			g.current = screen
			g.relayout()
			for _, scrolled := range []float64{0, 3, 1000} {
				for _, ships := range [][]sim.ShipID{nil, {1}, {2}, {3}, {1, 2, 3}} {
					var its []item
					g.setShips(ships)
					switch s := g.screens[screen].(type) {
					case *economyScreen:
						s.scroll = [3]float64{scrolled, scrolled, scrolled}
						its, _, _ = s.items(g.bodyColony(g.selected))
					case *fleetsScreen:
						s.scroll = [4]float64{scrolled, scrolled, scrolled, scrolled}
						its, _, _ = s.items()
					case *automationScreen:
						s.scroll = scrolled
						its, _ = s.items()
					}
					checkLayout(t, sz.name+" "+name, its, g.frame.main)
					if t.Failed() {
						return
					}
				}
			}
		}
	}
}

// In the default window the texts that matter fit without a cut.
func TestLabelsFit(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navEconomy
	g.relayout()
	s := g.screens[navEconomy].(*economyScreen)
	l := g.rowsIn(splitShares(g.frame.main.Inset(g.p.Pad()), columnShares, 2*g.p.Pad())[0])
	c := g.bodyColony(g.selected)
	s.jobsColumn(l, c)
	m := g.rowsIn(splitShares(g.frame.main.Inset(g.p.Pad()), columnShares, 2*g.p.Pad())[1])
	s.facilitiesColumn(m, c)
	for _, it := range append(l.its, m.its...) {
		if got := g.fitText(it); got != it.text && !strings.HasPrefix(it.text, "Health strain") && !strings.HasPrefix(it.text, "Society") {
			t.Errorf("%q is cut to %q", it.text, got)
		}
	}
}

// Dragging a job's slider shows the targets it would set, and letting go
// sets them; the lock button keeps a job out of it.
func TestJobSlider(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navEconomy
	g.relayout()
	c := &g.world.Colonies[0]
	c.Allocation, c.Target = sim.Manual, [sim.NumJobs]float64{0.4, 0.2, 0.2, 0.2}
	find := func(match func(item) bool) item {
		t.Helper()
		its, _, _ := g.screens[navEconomy].(*economyScreen).items(c)
		i := slices.IndexFunc(its, match)
		if i < 0 {
			t.Fatal("item not found")
		}
		return its[i]
	}
	slider := func(j sim.Job) item {
		return find(func(it item) bool { return it.slider && it.key == any(jobKey{c.ID, j}) })
	}
	update := func(in ui.Input) {
		g.in = in
		if err := g.screens[navEconomy].Update(); err != nil {
			t.Fatal(err)
		}
	}
	lock := find(func(it item) bool { return it.cmd == sim.LockJob{Colony: c.ID, Job: sim.JobLifeSupport, On: true} }).r
	update(ui.Input{X: lock.X + 1, Y: lock.Y + 1, Pressed: true})
	if !c.Locked[sim.JobLifeSupport] || slider(sim.JobLifeSupport).slide != nil {
		t.Fatal("not locked")
	}
	r := slider(sim.JobResearch).r
	in := ui.Input{X: ui.SliderX(r, 0.2, 0, 1), Y: r.Y + r.H/2, Pressed: true, Held: true}
	update(in)
	in.Pressed, in.X = false, ui.SliderX(r, 0.4, 0, 1)
	update(in)
	if v := slider(sim.JobIndustry).v; c.Target[sim.JobResearch] != 0.2 || v < 0.099 || v > 0.101 {
		t.Errorf("while dragging: industry shown at %g, targets %v", v, c.Target)
	}
	in.Held = false
	update(in)
	if got := c.Target; got[sim.JobLifeSupport] != 0.4 || got[sim.JobResearch] != 0.4 || g.drag != nil {
		t.Errorf("after: targets %v, drag %v", got, g.drag)
	}
}

func TestShipLine(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	w := g.world
	sh := &w.Ships[0]
	home := w.Bodies[w.Home].Name
	if got, want := shipLine(w, sh, 0), sh.Name+" at "+home+" (manual)"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	sh.Manual, sh.Task.Kind, sh.Trip = false, sim.TaskScrap, &sim.Trip{Target: w.Home}
	if got, want := shipLine(w, sh, sim.Day), sh.Name+" → "+home+", to be scrapped (no contact, 24 hours)"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestColoniesTable(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	table := (&coloniesScreen{g: g}).tableData()
	if len(table.Rows) != 3 || len(table.Widths) != len(table.Columns) || len(table.Tips) != len(table.Columns) {
		t.Fatalf("%d rows, %d columns, %d widths, %d tips", len(table.Rows), len(table.Columns), len(table.Widths), len(table.Tips))
	}
	for _, r := range table.Rows {
		if len(r) != len(table.Columns) {
			t.Errorf("row %q does not match columns %q", r, table.Columns)
		}
	}
}
