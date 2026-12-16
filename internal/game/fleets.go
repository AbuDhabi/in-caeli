package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// fleetsScreen (F7) lists ships, gives orders to the selected ship, builds
// ships from classes and sets ship automation.
type fleetsScreen struct{ g *Game }

// cargoStep is how much one load or unload button moves, in t.
const cargoStep = 100

func (s *fleetsScreen) items() []item {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	var its []item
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
	shares := []float64{0.28, 0.26, 0.2, 0.26}

	// Column 1: ships.
	setCol(0, shares)
	label(fmt.Sprintf("Ships (%d)", len(w.Ships)))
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
			its = append(its, item{r: row(), text: "Found colony here", cmd: sim.FoundColony{Ship: sh.ID}})
			for _, r := range []sim.Resource{sim.Food, sim.ConsumerGoods, sim.Alloys, sim.Components} {
				if sh.Stats.Cargo > 0 {
					its = append(its, item{r: row(), text: fmt.Sprintf("Load %d t %v", cargoStep, r),
						cmd: sim.LoadCargo{Ship: sh.ID, Resource: r, Tonnes: cargoStep}})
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
	c := g.selectedColony()
	if c == nil {
		return its
	}
	if c.Count(sim.Shipyard, 0) == 0 {
		label("No shipyard at " + c.Name)
		label("  (needs orbital assembly)")
		return its
	}
	label("Build at " + c.Name)
	for i, cl := range w.Classes {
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
	return its
}

func (s *fleetsScreen) Update() error {
	s.g.updateItems(s.items())
	return nil
}

func (s *fleetsScreen) Draw(dst *ebiten.Image) { s.g.drawItems(dst, s.items()) }
