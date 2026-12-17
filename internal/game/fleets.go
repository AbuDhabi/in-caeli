package game

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// fleetsScreen (F7) lists ships, gives orders to the selected ship, builds
// ships from classes and sets ship automation.
type fleetsScreen struct {
	g      *Game
	scroll [4]float64 // rows scrolled in each column's list

	draft  *sim.ShipClass // the class being designed; nil when the designer is closed
	naming bool           // typing the draft's name
}

// cargoStep is how much one load or unload button moves, in t.
const cargoStep = 100

// fleetShares are the column widths of the fleets screen, as shares.
var fleetShares = []float64{0.28, 0.26, 0.2, 0.26}

// items lays out the screen. top returns each column's scroll, clamped to
// its list.
func (s *fleetsScreen) items() (its []item, top [4]float64) {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	var col ui.Rect
	y := 0.0
	setCol := func(i int, shares []float64) {
		x := area.X
		for _, sh := range shares[:i] {
			x += sh * area.W
		}
		col = ui.Rect{X: x, Y: area.Y, W: shares[i]*area.W - p.Pad(), H: area.H}
		y = col.Y
	}
	row := func() ui.Rect { r := ui.Rect{X: col.X, Y: y, W: col.W, H: p.RowHeight()}; y += rowH; return r }
	label := func(t string) { its = append(its, item{r: row(), text: t}) }
	shares := fleetShares
	// scroll fits the rows its[from:] of column i in the column.
	scroll := func(i, from int) {
		var rows []item
		rows, top[i] = scrollRows(its[from:], s.scroll[i], col.Y+col.H, rowH)
		its = append(its[:from], rows...)
	}

	// Column 1: ships.
	setCol(0, shares)
	label(fmt.Sprintf("Ships (%d)", len(w.Ships)))
	from := len(its)
	for i := range w.Ships {
		sh := &w.Ships[i]
		where := "-> " + w.Bodies[sh.TripTarget()].Name
		if sh.Trip == nil {
			where = "at " + w.Bodies[sh.Body].Name
		}
		id := sh.ID
		its = append(its, item{r: row(), text: sh.Name + "  " + where, on: id == g.ship,
			do: func() { g.ship, g.selected = id, sim.NoBody }})
	}
	scroll(0, from)

	// Column 2: orders for the selected ship.
	setCol(1, shares)
	sh := w.Ship(g.ship)
	if sh == nil {
		label("Select a ship")
	} else {
		label("Orders: " + sh.Name)
		if age := w.ShipReportAge(sh); age > 0 {
			label("  orders arrive in " + formatDuration(age))
		}
		if sh.Trip == nil {
			from := len(its)
			col := w.ColonyAt(sh.Body)
			ours := col != nil && col.Owner == 0
			if col == nil {
				its = append(its, item{r: row(), text: "Found colony here", cmd: sim.FoundColony{Ship: sh.ID}})
			}
			if ours && sh.Colonists > 0 {
				its = append(its, item{r: row(), text: fmt.Sprintf("Settle %d colonists here", sh.Colonists), cmd: sim.Settle{Ship: sh.ID}})
			}
			if ours && sh.Colonists < sh.Stats.PeopleCapacity() {
				its = append(its, item{r: row(), text: "Load colonists", cmd: sim.LoadColonists{Ship: sh.ID}})
			}
			if room := sh.Stats.Cargo/1000 - sh.Cargo.Total(); ours && room >= 1 {
				for r := range sim.NumResources {
					if t := math.Floor(min(cargoStep, room, col.Stock[r])); t >= 1 {
						its = append(its, item{r: row(), text: fmt.Sprintf("Load %.0f t %v", t, r),
							cmd: sim.LoadCargo{Ship: sh.ID, Resource: r, Tonnes: t}})
					}
				}
			}
			for _, it := range w.Assemblable(sh) {
				its = append(its, item{r: row(), text: "Assemble " + sim.ItemName(it.Type, it.Product),
					cmd: sim.BuildFromShip{Ship: sh.ID, Type: it.Type, Product: it.Product}})
			}
			for r, t := range sh.Cargo {
				if t > 0 {
					its = append(its, item{r: row(), text: fmt.Sprintf("Unload %.0f t %v", t, sim.Resource(r)),
						cmd: sim.LoadCargo{Ship: sh.ID, Resource: sim.Resource(r), Tonnes: -t}})
				}
			}
			if t := w.Towed(sh); t != nil {
				its = append(its, item{r: row(), text: "Release " + t.Name, cmd: sim.ReleaseTow{Tug: sh.ID}})
			} else if sh.Stats.Tow {
				for i := range w.Ships {
					if o := &w.Ships[i]; w.CanTow(sh, o) == nil {
						its = append(its, item{r: row(), text: "Tow " + o.Name, cmd: sim.TowShip{Tug: sh.ID, Target: o.ID}})
					}
				}
			}
			scroll(1, from)
		}
		if t := w.Tug(sh); t != nil {
			label("  in tow by " + t.Name)
		} else if sh.Task.Kind != sim.TaskScrap {
			its = append(its, item{r: row(), text: "Scrap at the nearest shipyard", cmd: sim.ScrapShip{Ship: sh.ID}})
		} else {
			label("  going to be scrapped")
		}
	}

	// Column 3: destinations for the selected ship.
	setCol(2, shares)
	if sh != nil {
		label("Send to")
		here := w.ShipPlace(sh, w.Time).System
		if sh.Stats.WarpSpeed > 0 {
			if g.star >= 0 && g.star != here {
				its = append(its, item{r: row(), text: w.Systems[g.star].Name + " (galaxy map selection)",
					cmd: sim.SendToSystem{Ship: sh.ID, System: g.star}})
			}
			if here != w.HomeSystem() {
				its = append(its, item{r: row(), text: "Home: " + w.Bodies[w.Home].Name, cmd: sim.MoveShip{Ship: sh.ID, Target: w.Home}})
			}
		}
		from := len(its)
		for _, b := range w.Bodies {
			if b.Kind == sim.KindStar || b.ID == sh.Body || b.System != here {
				continue
			}
			mark := ""
			if !w.DepositsKnown(b.ID) {
				mark = " (unsurveyed)"
			}
			its = append(its, item{r: row(), text: b.Name + mark, cmd: sim.MoveShip{Ship: sh.ID, Target: b.ID}})
		}
		scroll(2, from)
	}

	// Column 4: automation, shipyard.
	setCol(3, shares)
	next := func(m sim.AutoMode) sim.AutoMode { return (m + 1) % 3 }
	its = append(its, item{r: row(), text: "Survey ships: " + w.SurveyAuto.Mode.String(), cmd: sim.SetSurveyMode{Mode: next(w.SurveyAuto.Mode)}})
	if len(w.SurveyAuto.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d survey trips", len(w.SurveyAuto.Proposals)), cmd: sim.AcceptSurveyProposals{}})
	}
	its = append(its, item{r: row(), text: "Logistics: " + w.Logistics.Mode.String(), cmd: sim.SetLogisticsMode{Mode: next(w.Logistics.Mode)}})
	if len(w.Logistics.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d deliveries", len(w.Logistics.Proposals)), cmd: sim.AcceptDeliveries{}})
	}
	its = append(its, item{r: row(), text: "Defense: " + w.DefenseAuto.Mode.String(), cmd: sim.SetDefenseMode{Mode: next(w.DefenseAuto.Mode)}})
	if len(w.DefenseAuto.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d defense trips", len(w.DefenseAuto.Proposals)), cmd: sim.AcceptDefenseProposals{}})
	}
	its = append(its, item{r: row(), text: "Resettlement: " + w.Resettlement.Mode.String(), cmd: sim.SetResettlementMode{Mode: next(w.Resettlement.Mode)}})
	if len(w.Resettlement.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d resettlement trips", len(w.Resettlement.Proposals)), cmd: sim.AcceptResettlement{}})
	}
	c := g.selectedColony()
	if c == nil {
		return its, top
	}
	its = append(its, item{r: row(), text: "Design a ship class", do: func() { s.draft = &sim.ShipClass{Name: "New class"} }})
	its = append(its, g.colonySwitcher(row(), "Build at "+c.Name)...)
	if c.Count(sim.Shipyard, 0) == 0 {
		label("  No shipyard here")
		label("  (needs orbital assembly)")
		return its, top
	}
	for i, cl := range w.Classes {
		if cl.Retired {
			continue
		}
		st := cl.Stats()
		its = append(its, item{r: row(), text: fmt.Sprintf("+ %s (%.0f days)", cl.Name, st.Work/sim.ShipyardCapacity/float64(c.Count(sim.Shipyard, 0))),
			cmd: sim.AddShipOrder{Colony: c.ID, Class: i}})
	}
	for i, o := range c.ShipQueue {
		st := w.Classes[o.Class].Stats()
		text := fmt.Sprintf("x %s %.0f%%", w.Classes[o.Class].Name, 100*o.Progress/st.Work)
		if !o.Paid {
			text += " (waiting)"
		}
		its = append(its, item{r: row(), text: text, cmd: sim.RemoveShipOrder{Colony: c.ID, Index: i}})
	}
	for _, o := range w.OrdersTo(c.ID, true) {
		its = append(its, item{r: row(), text: inTransit(w, o), dim: true})
	}
	return its, top
}

func (s *fleetsScreen) Update() error {
	g := s.g
	if s.draft != nil {
		its := s.designItems()
		if s.naming {
			g.typing = true
			if v := ui.EditText(s.draft.Name, g.typed, g.backspaces); len([]rune(v)) <= 40 {
				s.draft.Name = v
			}
			i := slices.IndexFunc(its, func(it item) bool { return strings.HasPrefix(it.text, "Name: ") })
			if g.in.Pressed && !g.in.Clicked(its[i].r) {
				s.naming = false
			}
		}
		g.updateItems(its)
		return nil
	}
	its, top := s.items()
	s.scroll = top
	if _, wy := ebiten.Wheel(); wy != 0 && g.frame.main.Contains(g.in.X, g.in.Y) {
		area := g.frame.main.Inset(g.p.Pad())
		x := area.X
		for i, sh := range fleetShares {
			if g.in.X < x+sh*area.W {
				s.scroll[i] = max(0, s.scroll[i]-wy)
				break
			}
			x += sh * area.W
		}
	}
	g.updateItems(its)
	return nil
}

func (s *fleetsScreen) Draw(dst *ebiten.Image) {
	if s.draft != nil {
		s.g.drawItems(dst, s.designItems())
		return
	}
	its, _ := s.items()
	s.g.drawItems(dst, its)
}
