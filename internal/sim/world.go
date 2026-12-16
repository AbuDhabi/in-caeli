// Package sim holds the game world and its rules. It must not import Ebitengine.
package sim

// World is the whole game state.
type World struct {
	Time Time
}

// Tick advances the world by one tick (one game hour).
func (w *World) Tick() {
	w.Time += Hour
}
