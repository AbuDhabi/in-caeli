package game

import (
	"fmt"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// Picking a destination: F7 opens a map on which a double click sends the
// selected ships to what it hits. Game.picking is set meanwhile.

// pickOn starts picking on screen, navGalaxy or navSystem; the system map
// shows system sys.
func (g *Game) pickOn(screen int, sys sim.SystemID) {
	g.picking = true
	g.selected = sim.NoBody // the camera would follow it
	if screen == navSystem && g.system != sys {
		g.openSystem(sys)
	}
	g.current = screen
}

// checkPicking ends picking when no map or no selected ship is left.
func (g *Game) checkPicking() {
	if g.current != navGalaxy && g.current != navSystem || len(g.selectedShips()) == 0 {
		g.picking = false
	}
}

// stopPicking goes back to the ships.
func (g *Game) stopPicking() { g.picking, g.selected, g.current = false, sim.NoBody, navFleets }

// pickHint is the message shown while picking.
func (g *Game) pickHint() string {
	sel := g.selectedShips()
	if len(sel) == 0 {
		return ""
	}
	who := g.world.Ship(sel[0]).Name
	if len(sel) > 1 {
		who = fmt.Sprintf("%d ships", len(sel))
	}
	if g.current == navGalaxy {
		return "Where to send " + who + ": double click a system, or click a body in the list. Esc cancels."
	}
	return "Where to send " + who + ": double click a body of " + g.world.Systems[g.system].Name + ". Esc cancels."
}

// pickSystem opens the map of system id to pick a body on or, if nobody has been
// there, sends the selected ships to the system.
func (g *Game) pickSystem(id sim.SystemID) {
	if g.world.Systems[id].Visited {
		g.openSystem(id)
		return
	}
	g.sendPicked(func(o *sim.Ship) sim.Command { return sim.SendToSystem{Ship: o.ID, System: id} })
}

// pickBody sends the selected ships to body id.
func (g *Game) pickBody(id sim.BodyID) { g.sendPicked(moveTo(id, len(g.selectedShips()) > 1)) }

// sendPicked gives the selected ships the commands of mk and ends picking,
// unless none of them went.
func (g *Game) sendPicked(mk func(*sim.Ship) sim.Command) {
	g.orderShips(mk, func(went int, notice string) {
		if went > 0 {
			g.stopPicking()
		} else if notice == "" {
			g.notify("Already there")
		}
	})
}

// shipsSystem returns the system in which the ship picked last is as far as we
// know, or -1 if it is in warp or none is selected.
func (g *Game) shipsSystem() sim.SystemID {
	sel := g.selectedShips()
	if len(sel) == 0 {
		return -1
	}
	sh, age := g.world.KnownShip(g.world.Ship(sel[len(sel)-1]))
	return g.world.ShipPlace(sh, g.world.Time-age).System
}

// pickTip is the tooltip of a destination called name in system sys: its name,
// and the warnings about a warp trip there.
func (g *Game) pickTip(name string, sys sim.SystemID) string {
	sel := g.selectedShips()
	if len(sel) == 0 || sys == g.shipsSystem() {
		return name
	}
	sh, _ := g.world.KnownShip(g.world.Ship(sel[len(sel)-1]))
	_, tip := warpWarning(g.world, sh, sys)
	return name + tip
}

// moveTo makes the command that sends a ship to body b. With many, ships that
// are there already are left out.
func moveTo(b sim.BodyID, many bool) func(*sim.Ship) sim.Command {
	return func(o *sim.Ship) sim.Command {
		if many && o.Trip == nil && o.Body == b {
			return nil
		}
		return sim.MoveShip{Ship: o.ID, Target: b}
	}
}
