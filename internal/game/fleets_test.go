package game

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

func TestPickShips(t *testing.T) {
	order := []sim.ShipID{1, 2, 3, 4, 5}
	for _, tt := range []struct {
		name        string
		sel         []sim.ShipID
		anchor, id  sim.ShipID
		ctrl, shift bool
		want        []sim.ShipID
	}{
		{"plain click", []sim.ShipID{1, 2}, 2, 4, false, false, []sim.ShipID{4}},
		{"ctrl adds", []sim.ShipID{1}, 1, 3, true, false, []sim.ShipID{1, 3}},
		{"ctrl removes", []sim.ShipID{1, 3, 4}, 4, 3, true, false, []sim.ShipID{1, 4}},
		{"shift range", []sim.ShipID{2}, 2, 4, false, true, []sim.ShipID{2, 3, 4}},
		{"shift range upward ends at the click", []sim.ShipID{4}, 4, 2, false, true, []sim.ShipID{4, 3, 2}},
		{"shift without anchor", nil, 0, 3, false, true, []sim.ShipID{3}},
	} {
		if got := pickShips(order, tt.sel, tt.anchor, tt.id, tt.ctrl, tt.shift); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestShipsInBox(t *testing.T) {
	vs := []shipView{{id: 1, x: 10, y: 10}, {id: 2, x: 50, y: 20}, {id: 3, x: 30, y: 80}}
	if got := shipsInBox(vs, 60, 0, 0, 40); !slices.Equal(got, []sim.ShipID{1, 2}) {
		t.Errorf("got %v, want [1 2]", got)
	}
}

// On the galaxy map a click or a box selects the ships at a star and those in
// warp, and the button of F7 counts them.
func TestSelectShipsOnGalaxyMap(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navGalaxy
	g.relayout()
	w, m := g.world, g.screens[navGalaxy].(*galaxyMap)
	mouse := func(x, y float64, pressed, held bool) {
		t.Helper()
		g.updates++
		g.in.X, g.in.Y, g.in.Pressed, g.in.Held = x, y, pressed, held
		if err := m.Update(); err != nil {
			t.Fatal(err)
		}
	}
	mouse(-1, -1, false, false) // lays the map out
	home := w.HomeSystem()
	hx, hy := w.GalaxyPosition(home)
	for i := range w.Ships[:2] { // half way through warp together
		w.Ships[i].Trip = &sim.Trip{Target: w.Home, Arrive: 1000, FTL: &sim.FTL{From: home, To: home, FromX: hx, FromY: hy, ToX: hx + 4, ToY: hy,
			Out: sim.Trip{Arrive: w.Time - 100}, In: sim.Trip{Depart: w.Time + 100, Arrive: w.Time + 200}}}
	}
	m.cam.X, m.cam.Y, m.cam.Zoom = hx, hy, 0.01
	vs := m.shipViews()
	warp, orbit := vs[0], vs[2]
	if warp.x == orbit.x || vs[1] != (shipView{2, warp.x, warp.y, warp.tx, warp.ty}) || len(shipsAt(vs, orbit.x, orbit.y, 1)) != len(vs)-2 {
		t.Fatalf("ships at %+v", vs)
	}
	check := func(name string, want int, label string) {
		t.Helper()
		if got := len(g.selectedShips()); got != want || g.navLabel(navFleets) != label {
			t.Errorf("%s: %d ships, want %d; button %q", name, got, want, g.navLabel(navFleets))
		}
	}
	mouse(warp.x, warp.y, true, true)
	mouse(warp.x, warp.y, false, false)
	check("click", 2, "F7 Fleets (2)")

	mouse(orbit.x+200, orbit.y-100, true, true)
	check("press on empty space", 0, "F7 Fleets")
	mouse(orbit.x-20, orbit.y+5, false, true)
	mouse(orbit.x-20, orbit.y+5, false, false)
	check("box around the home ships", len(vs)-2, fmt.Sprintf("F7 Fleets (%d)", len(vs)-2))

	// A double click on the star opens its map; the box does not go on after.
	sx, sy := m.cam.WorldToScreen(hx, hy)
	mouse(sx, sy, true, true)
	mouse(sx, sy, false, false)
	if g.star != home {
		t.Errorf("star %d selected", g.star)
	}
	mouse(sx, sy, true, true)
	if g.current != navSystem {
		t.Errorf("on screen %d", g.current)
	}
	g.updates += 100
	mouse(sx+300, sy-300, false, false)
	check("back on the map", 0, "F7 Fleets")
}

func TestToggleShips(t *testing.T) {
	for _, tt := range []struct{ sel, ids, want []sim.ShipID }{
		{nil, []sim.ShipID{1, 2}, []sim.ShipID{1, 2}},
		{[]sim.ShipID{3, 1}, []sim.ShipID{1, 2}, []sim.ShipID{3, 1, 2}},
		{[]sim.ShipID{3, 1, 2}, []sim.ShipID{1, 2}, []sim.ShipID{3}},
	} {
		if got := toggleShips(tt.sel, tt.ids); !slices.Equal(got, tt.want) {
			t.Errorf("%v with %v: %v, want %v", tt.sel, tt.ids, got, tt.want)
		}
	}
}

// A fleet is one row until it is opened; a click selects all its ships, and
// they carry out an order together or not at all.
// The rows for soldiers load, land and count them.
func TestTroopRows(t *testing.T) {
	for _, tt := range []struct {
		soldiers float64
		army     bool
		want     string
	}{{0, true, "none"}, {1e6, true, "1 army"}, {1.4e6, true, "2 armies (1.40 million people)"}, {1000, false, "1 battalion"}, {12000, false, "12 battalions"}} {
		if got := formatForce(tt.soldiers, tt.army); got != tt.want {
			t.Errorf("%g soldiers: %q, want %q", tt.soldiers, got, tt.want)
		}
	}
	g := testGame(t, 1920, 1080, 1)
	w := g.world
	home := &w.Colonies[0]
	home.Uprising = nil
	home.Marines, home.Army = 3000, 1e6
	s := &fleetsScreen{g: g}
	press := func(start string) {
		t.Helper()
		l := g.rowsIn(g.frame.main) // the whole column, not only what fits
		s.ordersColumn(l)
		its := l.its
		i := slices.IndexFunc(its, func(it item) bool { return strings.HasPrefix(it.text, start) })
		switch {
		case i < 0:
			t.Fatalf("no %q", start)
		case its[i].do != nil:
			its[i].do()
		default:
			g.apply(its[i].cmd)
		}
	}
	var legions, goliaths []sim.ShipID
	for i := range w.Ships {
		switch w.Ships[i].Stats.Troops {
		case 2000:
			legions = append(legions, w.Ships[i].ID)
		case 1e6:
			goliaths = append(goliaths, w.Ships[i].ID)
		}
	}
	g.setShips(legions[:2])
	press("Load marines from ")
	if a, b := w.Ship(legions[0]).Marines, w.Ship(legions[1]).Marines; a != 2000 || b != 1000 || home.Marines != 0 {
		t.Errorf("%g and %g marines aboard, %g left", a, b, home.Marines)
	}
	press("Land ")
	if home.Marines != 3000 {
		t.Errorf("%g marines landed", home.Marines)
	}
	g.setShips(goliaths[:1])
	press("Load an army from ")
	if w.Ship(goliaths[0]).Army != 1e6 || home.Army != 0 {
		t.Errorf("army of %g aboard", w.Ship(goliaths[0]).Army)
	}
	press("Land ")

	// A captured ship has no troop bays. Its marines go back or land.
	cruiser := slices.IndexFunc(w.Ships, func(o sim.Ship) bool {
		return o.Stats.Attack > 0 && o.Stats.Troops == 0 && o.Trip == nil && o.Body == home.Body
	})
	if cruiser < 0 {
		t.Fatal("no warship at home")
	}
	prize := &w.Ships[cruiser]
	prize.Crew, prize.Marines = 0, 1000
	need := float64(prize.Stats.Crew)
	g.setShips([]sim.ShipID{prize.ID})
	press("Send " + formatNumber(1000-need) + " spare marines back")
	if prize.Marines != need {
		t.Errorf("%g marines stay aboard, want %g", prize.Marines, need)
	}
	press("Land ")
	if prize.Marines != 0 || home.Marines != 3000+need {
		t.Errorf("%g marines aboard, %g at home", prize.Marines, home.Marines)
	}
	g.setShips(goliaths[:1])
	home.RobotArmy = 1.4e6
	press("Load a robot army from ")
	if got := forcesText(home.Army, 0, home.RobotArmy, 0); got != "1 army, 1 robot army (400000 robots)" || w.Ship(goliaths[0]).RobotArmy != 1e6 {
		t.Errorf("%g robots aboard, at home %s", w.Ship(goliaths[0]).RobotArmy, got)
	}
}

func TestFleets(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	w, s := g.world, g.screens[navFleets].(*fleetsScreen)
	list := func() []item {
		l := g.rowsIn(g.frame.main)
		return l.its[s.shipsColumn(l):]
	}
	press := func(its []item, text string) {
		t.Helper()
		i := slices.IndexFunc(its, func(it item) bool { return strings.HasPrefix(it.text, text) })
		if i < 0 {
			t.Fatalf("no button %q", text)
		}
		if its[i].do != nil {
			its[i].do()
		} else if err := w.Apply(its[i].cmd); err != nil {
			t.Fatal(err)
		}
	}
	orders := func() []item {
		l := g.rowsIn(g.frame.main)
		s.ordersColumn(l)
		return l.its
	}
	loose := len(list())
	g.setShips([]sim.ShipID{5, 7, 9})
	press(orders(), "Form a new fleet")
	its := list()
	if len(its) != loose-3+2 || its[0].text != "Fleet 1 (3) at "+w.Bodies[w.Home].Name || !its[0].on || its[1].text != "show" {
		t.Fatalf("%d rows instead of %d, first %+v", len(its), loose, its[0])
	}
	press(its, "show")
	if its = list(); len(its) != loose+2 || its[1].text != "hide" || !its[2].on {
		t.Errorf("open: %d rows, want %d", len(its), loose+2)
	}
	if got := shipOrder(w)[:4]; !slices.Equal(got, []sim.ShipID{5, 7, 9, 1}) {
		t.Errorf("order %v", got)
	}
	g.setShips([]sim.ShipID{1})
	press(its, "Fleet 1")
	if got := g.selectedShips(); !slices.Equal(got, []sim.ShipID{5, 7, 9}) {
		t.Errorf("selected %v", got)
	}

	// Two liners with room and a warship: refused for the fleet, with a word
	// why, but the liners alone can.
	for _, id := range g.selectedShips() {
		sh := w.Ship(id)
		sh.Stats.Colonists, sh.Stats.Passengers, sh.Colonists = 0, 100, 0
	}
	w.Ship(9).Stats.Passengers = 0
	press(orders(), "Load 200 people")
	if w.Ship(5).Colonists != 0 || !strings.HasPrefix(g.notice, "Fleet 1 refused: ") {
		t.Errorf("%d aboard, notice %q", w.Ship(5).Colonists, g.notice)
	}
	g.setShips([]sim.ShipID{5, 7})
	press(orders(), "Load 200 people")
	if w.Ship(5).Colonists != 100 || w.Ship(7).Colonists != 100 {
		t.Error("two ships of a fleet did not load on their own")
	}
	g.setShips([]sim.ShipID{5, 7, 9})
	press(orders(), "Disband Fleet 1")
	if len(list()) != loose {
		t.Error("the fleet is still listed")
	}
}

// F7 sets what ships bombard and whether their troops land, and sends the
// troops down.
func TestStances(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	w := g.world
	w.Polities = append(w.Polities, sim.Polity{ID: sim.PolityID(len(w.Polities) + 1), Name: "Foes", Level: -1, War: true})
	b := sim.BodyID(4)
	w.Colonies = append(w.Colonies, sim.Colony{ID: sim.ColonyID(len(w.Colonies)), Name: "Target", Body: b, Owner: w.Polities[len(w.Polities)-1].ID, Pops: []sim.Pop{{Size: 1e6}}})
	w.Ships = []sim.Ship{
		{ID: 1, Name: "Gun", Body: b, HP: 1, Crew: 1, Stats: sim.ClassStats{Attack: 10, Crew: 1}},
		{ID: 2, Name: "Bus", Body: b, HP: 1, Crew: 1, Marines: 1000, Stats: sim.ClassStats{Troops: 1000, Crew: 1}},
	}
	var l *rowList
	rows := func(ids ...sim.ShipID) {
		g.setShips(ids)
		l = g.rowsIn(ui.Rect{X: 0, Y: 0, W: 200, H: 600})
		g.screens[navFleets].(*fleetsScreen).stanceRows(l, ids)
	}
	find := func(text string) *item {
		if i := slices.IndexFunc(l.its, func(it item) bool { return it.text == text }); i >= 0 {
			return &l.its[i]
		}
		return nil
	}
	press := func(text string) {
		t.Helper()
		it := find(text)
		if it == nil {
			t.Fatalf("no %q", text)
		}
		if it.do != nil {
			it.do()
		} else if err := w.Apply(it.cmd); err != nil {
			t.Fatal(err)
		}
	}
	rows(1)
	if !find("Military").on || find("No military targets here") == nil || find("Drop troops: by themselves") != nil {
		t.Errorf("gunship: %v", l.its)
	}
	press("All")
	if rows(1); !find("All").on || find("Military").on || find("Bombarding Target") == nil {
		t.Errorf("gunship set to all: %v", l.its)
	}
	rows(1, 2)
	press("Nothing")
	if find("Fighting at Target") == nil {
		t.Errorf("both: %v", l.its)
	}
	press("Call the troops back")
	rows(1, 2)
	if w.Ship(1).Bombs != sim.BombardNothing || !w.Ship(2).HoldTroops || find("Drop troops: only on order") == nil || find("Fighting at Target") != nil {
		t.Errorf("called back: %v", l.its)
	}
	press("Drop troops on Target")
	if rows(2); !w.Ship(2).Drop || find("Fighting at Target") == nil || find("Drop troops on Target") != nil {
		t.Errorf("dropped: %v", l.its)
	}
	w.Fleets = []sim.Fleet{{Polity: w.Polities[len(w.Polities)-1].ID, Body: b, Target: sim.NoBody, HP: 1}}
	if rows(2); find("Cannot land at Target yet") == nil {
		t.Errorf("under a fleet: %v", l.its)
	}
	for _, it := range l.its {
		if g.fitText(it) != it.text {
			t.Errorf("%q cut to %q", it.text, g.fitText(it))
		}
	}
}

// The buttons for colonization by itself set every selected ship with a colony
// module, and say why they are off for manual ships.
func TestColonizeRows(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	w := g.world
	w.Ships = []sim.Ship{
		{ID: 1, Name: "Ark", Body: w.Home, HP: 1, Crew: 1, Stats: sim.ClassStats{Colonists: 100, Crew: 1}},
		{ID: 2, Name: "Scout", Body: w.Home, HP: 1, Crew: 1, Stats: sim.ClassStats{Survey: 1, Crew: 1}},
	}
	rows := func(ids ...sim.ShipID) []item {
		g.setShips(ids)
		l := g.rowsIn(ui.Rect{X: 0, Y: 0, W: 200, H: 600})
		g.screens[navFleets].(*fleetsScreen).colonizeRows(l, ids)
		return l.its
	}
	if its := rows(2); len(its) != 0 {
		t.Errorf("scout: %v", its)
	}
	its := rows(1, 2)
	if len(its) != 4 || !its[1].on || its[3].text != "Anywhere" {
		t.Fatalf("both: %v", its)
	}
	its[3].do()
	if its = rows(1); w.Ships[0].Colonize != sim.ColonizeAnywhere || its[1].on || !its[3].on || g.notice != "" {
		t.Errorf("after the click: mode %d, %v, notice %q", w.Ships[0].Colonize, its, g.notice)
	}
	w.Ships[0].Manual = true
	if its = rows(1); len(its) != 1 {
		t.Errorf("manual: %v", its)
	}
}

// A tanker offers to refuel the other ships here, and they to refuel from it.
func TestTankerRows(t *testing.T) {
	g := testGame(t, 1280, 720, 1)
	g.current = navFleets
	g.relayout()
	w := g.world
	dry := sim.ClassStats{Propellant: 1e6, Crew: 1}
	w.Ships = []sim.Ship{
		{ID: 1, Name: "Tanker", Body: 4, HP: 1, Crew: 1, Propellant: 1e7, Stats: sim.ClassStats{Refuels: true, Propellant: 1e7, Crew: 1}},
		{ID: 2, Name: "A", Body: 4, HP: 1, Crew: 1, Stats: dry},
		{ID: 3, Name: "B", Body: 4, HP: 1, Crew: 1, Stats: dry},
	}
	rows := func(ids ...sim.ShipID) []string {
		g.setShips(ids)
		l := g.rowsIn(ui.Rect{X: 0, Y: 0, W: 200, H: 600})
		g.screens[navFleets].(*fleetsScreen).tankerRows(l, ids)
		var texts []string
		for _, it := range l.its {
			texts = append(texts, it.text)
		}
		return texts
	}
	for _, tt := range []struct {
		sel  []sim.ShipID
		want []string
	}{
		{[]sim.ShipID{1}, []string{"Refuel the ships here"}},
		{[]sim.ShipID{2}, []string{"Refuel from Tanker"}},
		{[]sim.ShipID{2, 3}, []string{"Refuel 2 from Tanker"}},
		{[]sim.ShipID{1, 2}, []string{"Refuel the ships here", "Refuel 1 from Tanker"}},
	} {
		if got := rows(tt.sel...); !slices.Equal(got, tt.want) {
			t.Errorf("%v: %q, want %q", tt.sel, got, tt.want)
		}
	}
	if err := w.Apply(sim.RefuelShips{From: 1}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []sim.ShipID{1, 2} {
		if got := rows(id); len(got) != 0 {
			t.Errorf("all full, ship %d: %q", id, got)
		}
	}
}
