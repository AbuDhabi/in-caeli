// Package sim holds the game world and its rules. It must not import Ebitengine.
package sim

// World is the whole game state.
type World struct {
	Seed   uint64 // seed for all generation
	Time   Time
	Bodies []Body // index is BodyID
	Home   BodyID // the player's home world
}

// Tick advances the world by one tick (one game hour).
func (w *World) Tick() {
	w.Time += Hour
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
