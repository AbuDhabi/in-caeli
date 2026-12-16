package game

import "testing"

func TestTicksForUpdate(t *testing.T) {
	// Ticks over 60 Updates (one real second) per speed.
	tests := []struct {
		speed int
		want  int
	}{
		{0, 0},
		{1, 4},
		{2, 60},
		{3, 360},
		{4, 1440},
	}
	for _, tt := range tests {
		got := 0
		for n := range uint64(60) {
			got += ticksForUpdate(tt.speed, n)
		}
		if got != tt.want {
			t.Errorf("speed %d: %d ticks per 60 Updates, want %d", tt.speed, got, tt.want)
		}
	}
}
