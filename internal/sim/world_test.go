package sim

import "testing"

func TestTick(t *testing.T) {
	var w World
	for range 24 {
		w.Tick()
	}
	if w.Time != 86400 {
		t.Errorf("after 24 ticks Time = %d s, want 86400", w.Time)
	}
}
