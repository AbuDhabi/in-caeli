// Package sim holds the game world and its rules. It must not import Ebitengine.
package sim

import "math/rand/v2"

// World is the whole game state.
type World struct {
	Seed     uint64 // seed for all generation
	Empire   string // display name of the player's empire
	Time     Time
	Bodies   []Body   // index is BodyID
	Home     BodyID   // the player's home world
	Colonies []Colony // index is ColonyID

	Research Research

	rngSrc *rand.PCG // the running simulation's random source; see rand()
	rng    *rand.Rand

	Events         []Event
	AutoPause      map[EventKind]bool // per-kind overrides of the default auto-pause
	PauseRequested bool               // an event asks the client to pause; the client clears it
}

// Tick advances the world by one tick (one game hour). Daily and monthly
// steps run when the new time starts a day or month.
func (w *World) Tick() {
	w.Time += Hour
	if w.Time.IsDayStart() {
		for i := range w.Colonies {
			c := &w.Colonies[i]
			w.produce(c)
			w.construct(c)
			w.automate(c)
		}
		w.researchStep()
	}
	if w.Time.IsMonthStart() {
		for i := range w.Colonies {
			w.grow(&w.Colonies[i])
		}
		w.automateResearch()
	}
}

// BodyPosition returns the position of body id at time t in the system
// frame, in m. Moons add their parent's position.
func (w *World) BodyPosition(id BodyID, t Time) (x, y float64) {
	b := &w.Bodies[id]
	x, y = b.Orbit.Position(t)
	if b.Parent != NoBody {
		px, py := w.BodyPosition(b.Parent, t)
		x, y = x+px, y+py
	}
	return x, y
}
