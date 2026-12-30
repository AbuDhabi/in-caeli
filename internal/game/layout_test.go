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
	c.Army, c.Marines, c.ArmyReserve = 1.4e6, 2500, 3e5
	c.Training = []sim.Training{{Army: true, People: 6e5, Ordered: 1000 * sim.Year, Ready: 1001 * sim.Year}, {Reserve: true, People: 1000, Ready: sim.Year / 3}}
	c.Uprising = &sim.Uprising{Source: sim.AutomatedLab, Machines: 1e6, Held: 0.2}
	c.CivilWar = &sim.CivilWar{Faction: sim.Militarists, Held: 0.3}
	c.ArmyFrom = []sim.Origin{{Colony: 1, Share: 0.5}}
	c.Goods, c.Foreign = 7.77e9, 7.77e9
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
	wd.Colonies[1].DemandUntil = sim.Year
	wd.Polities = append(wd.Polities, sim.Polity{ID: sim.PolityID(len(wd.Polities) + 1), Name: "Free State", Level: -1, Contact: sim.Contacted, ReturnUntil: sim.Year},
		sim.Polity{ID: sim.PolityID(len(wd.Polities) + 2), Name: "Foreign Dominion", Level: 6, Contact: sim.Contacted, War: true, PeaceUntil: sim.Year})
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
		for i := range 6 {
			g.world.Ships[i].Fleet = 1 + i/4 // fleets of 4 and 2 ships, the second listed
		}
		g.screens[navFleets].(*fleetsScreen).open = map[int]bool{2: true}
		for screen, name := range map[int]string{navEconomy: "F4", navPolitics: "F6", navFleets: "F7", navAutomation: "F9"} {
			g.current = screen
			g.relayout()
			for _, scrolled := range []float64{0, 3, 1000} {
				for _, ships := range [][]sim.ShipID{nil, {1}, {2}, {3}, {4}, {1, 2, 3}, {1, 2, 3, 4}, {1, 2, 3, 4, 5, 6, 7}} {
					var its []item
					g.setShips(ships)
					switch s := g.screens[screen].(type) {
					case *economyScreen:
						s.scroll = [3]float64{scrolled, scrolled, scrolled}
						its, _, _ = s.items(g.bodyColony(g.selected))
					case *politicsScreen:
						s.scroll = [2]float64{scrolled, scrolled}
						its, _ = s.items()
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

// The third column of F7 shows where ships go, and what they can do there.
func TestDestinationColumn(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	w := g.world
	column := func() []item {
		l := g.rowsIn(g.frame.main)
		g.screens[navFleets].(*fleetsScreen).targetsColumn(l)
		return l.its
	}
	find := func(text string) *item {
		its := column()
		if i := slices.IndexFunc(its, func(it item) bool { return it.text == text }); i >= 0 {
			return &its[i]
		}
		return nil
	}
	press := func(text string) {
		t.Helper()
		switch it := find(text); {
		case it == nil:
			t.Fatalf("no button %q", text)
		case it.do != nil:
			it.do()
		default:
			g.apply(it.cmd)
		}
	}
	to := sim.NoBody
	for i := range 3 {
		sh := &w.Ships[i]
		sh.Stats = w.Classes[2].Stats()
		sh.Supplies, sh.Propellant = 1e9, sh.Stats.Propellant
	}
	a, b := &w.Ships[0], &w.Ships[1]
	a.Stats.Colonists, a.Colonists = 10000, 0
	for i := range w.Bodies {
		if w.CanColonize(a, w.Bodies[i].ID) == nil && w.SystemOf(w.Bodies[i].ID) == w.HomeSystem() {
			to = w.Bodies[i].ID
			break
		}
	}
	if to == sim.NoBody {
		t.Fatal("nothing to colonize")
	}
	g.setShips([]sim.ShipID{a.ID})
	if find("No destination") == nil || find("Cancel order") != nil {
		t.Errorf("in orbit: %+v", column())
	}
	g.pickBody(to)
	name := w.Bodies[to].Name
	if it := find("Just go there"); find("Destination: "+name) == nil || it == nil || !it.on {
		t.Fatalf("on the way: %+v, notice %q", column(), g.notice)
	}
	press("Found a colony")
	if a.Task.Kind != sim.TaskColonize || !find("Found a colony").on || find("Just go there").on {
		t.Errorf("task %+v, notice %q", a.Task, g.notice)
	}
	press("Just go there")
	if a.Task.Kind != sim.TaskNone {
		t.Errorf("task %+v", a.Task)
	}

	// A ship without a colony module goes along; only the other founds one.
	g.setShips([]sim.ShipID{a.ID, b.ID})
	g.apply(sim.MoveShip{Ship: b.ID, Target: to})
	press("Found a colony")
	if a.Task.Kind != sim.TaskColonize || b.Task.Kind != sim.TaskNone || g.notice != "" {
		t.Errorf("tasks %+v and %+v, notice %q", a.Task, b.Task, g.notice)
	}
	press("Cancel order")
	if a.Trip != nil || b.Trip != nil || a.Task.Kind != sim.TaskNone || find("No destination") == nil {
		t.Errorf("after cancelling: %+v, %+v, notice %q", a.Trip, b.Trip, g.notice)
	}

	if got := g.navLabel(navFleets); got != "F7 Fleets (2)" {
		t.Errorf("nav button %q", got)
	}
	g.setShips(nil)
	if got := g.navLabel(navFleets); got != "F7 Fleets" {
		t.Errorf("nav button %q", got)
	}
}

// Several ships load and settle people together: those that can, in orbit and
// in contact.
func TestGroupLoadsPeople(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	w := g.world
	home := w.Colonies[0].Name
	var ids []sim.ShipID
	for i := range 5 {
		sh := &w.Ships[i]
		sh.Stats.Colonists, sh.Stats.Passengers, sh.Colonists = 0, 10000, 0
		ids = append(ids, sh.ID)
	}
	w.Ships[1].Colonists = 4000
	w.Ships[2].Trip = &sim.Trip{Target: w.Home}
	w.Ships[3].Stats.Passengers = 0
	w.Ships[4].Silent = &sim.Silence[sim.Ship]{}
	g.setShips(ids)
	press := func(text string) {
		t.Helper()
		l := g.rowsIn(g.frame.main)
		g.screens[navFleets].(*fleetsScreen).ordersColumn(l)
		i := slices.IndexFunc(l.its, func(it item) bool { return it.text == text })
		if i < 0 {
			t.Fatalf("no button %q", text)
		}
		l.its[i].do()
	}
	aboard := func() (n [5]int64) {
		for i := range n {
			n[i] = w.Ships[i].Colonists
		}
		return n
	}
	press("Load " + formatPeople(16000) + " people from " + home)
	if n := aboard(); n != [5]int64{10000, 10000, 0, 0, 0} {
		t.Errorf("loaded %v", n)
	}
	if g.notice != "" {
		t.Errorf("notice %q", g.notice)
	}
	w.Ships[2].Colonists = 7000
	press("Settle " + formatPeople(20000) + " people at " + home)
	if n := aboard(); n != [5]int64{0, 0, 7000, 0, 0} {
		t.Errorf("left aboard after settling %v", n)
	}
}

// Freighters load and unload together, with the totals on the buttons.
func TestGoodsRows(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	w := g.world
	mars := slices.IndexFunc(w.Bodies, func(b sim.Body) bool { return b.ID != w.Home && b.Kind == sim.KindRocky })
	home := w.Colonies[0].Name
	for i := range 3 {
		sh := &w.Ships[i]
		sh.Stats.Cargo, sh.Cargo = 5000, 0
	}
	w.Ships[2].Trip = &sim.Trip{Target: w.Home}
	w.Colonies[1].Goods, w.Colonies[2].Goods = 0, 0
	g.setShips([]sim.ShipID{1, 2, 3})
	press := func(text string) {
		t.Helper()
		l := g.rowsIn(g.frame.main)
		g.screens[navFleets].(*fleetsScreen).ordersColumn(l)
		i := slices.IndexFunc(l.its, func(it item) bool { return it.text == text })
		if i < 0 {
			t.Fatalf("no button %q", text)
		}
		l.its[i].do()
	}
	press("Load 10.0k t of goods from " + home)
	if w.Ships[0].Cargo != 5000 || w.Ships[1].Cargo != 5000 || w.Ships[2].Cargo != 0 {
		t.Errorf("loaded %g, %g and %g t", w.Ships[0].Cargo, w.Ships[1].Cargo, w.Ships[2].Cargo)
	}
	w.Ships[0].CargoFrom, w.Ships[1].CargoFrom = sim.BodyID(mars), sim.BodyID(mars)
	before := w.Colonies[0].Foreign
	press("Unload 10.0k t of goods at " + home)
	if got := w.Colonies[0].Foreign - before; got != 10000 || g.notice != "" {
		t.Errorf("unloaded %g t, notice %q", got, g.notice)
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
	n := g.rowsIn(splitShares(g.frame.main.Inset(g.p.Pad()), columnShares, 2*g.p.Pad())[2])
	goodsRows(n, g.world, c)
	for _, it := range slices.Concat(l.its, m.its, n.its) {
		if got := g.fitText(it); got != it.text && !strings.HasPrefix(it.text, "Health strain") && !strings.HasPrefix(it.text, "Society") {
			t.Errorf("%q is cut to %q", it.text, got)
		}
	}
}

// The colony screen says what the infrastructure does here: outputs on a
// habitable world, room on another.
func TestInfrastructureText(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	w, c := g.world, &g.world.Colonies[0]
	c.Infrastructure = 0.4 * w.Housing(c)
	if text, _ := infrastructureText(w, c); text != "Infrastructure 40%, output +10.0%" {
		t.Errorf("habitable: %q", text)
	}
	c.Infrastructure, w.Bodies[c.Body].Habitability = 3e6, 0
	if text, _ := infrastructureText(w, c); text != "Infrastructure for 3.00 million" {
		t.Errorf("not habitable: %q", text)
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
	checkTable(t, "F3", table, 3)
	i := slices.Index(table.Columns, "Stability")
	if i < 0 || table.Rows[0][i] != "orderly" || !strings.Contains(table.CellTip(0, i), "++ living conditions") ||
		table.Rows[0][i-1] != "populists" || table.Rows[0][i+1] != "devoted" || table.CellTip(0, 0) != "" {
		t.Errorf("columns %q, first row %q", table.Columns, table.Rows[0])
	}
}

// checkTable checks that t has rows rows and that all its parts fit together.
func checkTable(t *testing.T, name string, table ui.Table, rows int) {
	t.Helper()
	if len(table.Rows) != rows || len(table.Widths) != len(table.Columns) || len(table.Tips) != len(table.Columns) {
		t.Fatalf("%s: %d rows, %d columns, %d widths, %d tips", name, len(table.Rows), len(table.Columns), len(table.Widths), len(table.Tips))
	}
	for i, r := range table.Rows {
		if len(r) != len(table.Columns) {
			t.Errorf("%s: row %q does not match columns %q", name, r, table.Columns)
		}
		for j := range r {
			table.CellTip(i, j)
		}
	}
	for col, by := range table.SortBy {
		if len(by) != rows {
			t.Errorf("%s: %d values to sort column %d by", name, len(by), col)
		}
	}
}

// The words for stability, loyalty and factions fit their cells on F3 and F6.
func TestWordsFit(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	check := func(screen int, table ui.Table, area func() ui.Rect, first int) {
		g.current = screen
		g.relayout()
		cells := table.Cells(area())
		for i, words := range [][]string{{"militarists", "In power v"}, {"insurgency", "Stability v"}, {"rebellious", "Loyalty v"}} {
			for _, s := range words {
				if w, _ := g.p.Measure(s); w+g.p.Pad() > cells[first+i].W {
					t.Errorf("%s: %q takes %.0f of %.0f px", navItems[screen].name, s, w+g.p.Pad(), cells[first+i].W)
				}
			}
		}
	}
	f3 := g.screens[navColonies].(*coloniesScreen)
	table := f3.tableData()
	g.current = navColonies
	g.relayout()
	for i, s := range map[int]string{1: "surface", 2: "8.00G", 3: "20.9G", 5: "0.55?", 6: "43%"} {
		if w, _ := g.p.Measure(s); w+g.p.Pad() > table.Cells(f3.area())[i].W {
			t.Errorf("F3: %q is cut", s)
		}
	}
	check(navColonies, table, f3.area, slices.Index(table.Columns, "In power"))
	f6 := g.screens[navPolitics].(*politicsScreen)
	worlds, ids := f6.worlds()
	check(navPolitics, worlds, func() ui.Rect { return f6.columns()[2] }, 1)
	checkTable(t, "F6", worlds, len(ids))

	g.current = navPolitics
	g.relayout()
	its, _ := f6.items()
	for _, it := range its {
		if got := g.fitText(it); got != it.text {
			t.Errorf("F6: %q is cut to %q", it.text, got)
		}
	}
}
