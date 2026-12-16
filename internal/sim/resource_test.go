package sim

import "testing"

func TestStockpileTake(t *testing.T) {
	tests := []struct {
		name               string
		have, ask          float64
		wantTaken, wantNow float64
	}{
		{"enough", 10, 4, 4, 6},
		{"exact", 5, 5, 5, 0},
		{"short", 3, 10, 3, 0},
		{"empty", 0, 1, 0, 0},
		{"negative ask", 5, -2, 0, 5},
	}
	for _, tt := range tests {
		var s Stockpile
		s.Add(Metals, tt.have)
		got := s.Take(Metals, tt.ask)
		if got != tt.wantTaken || s[Metals] != tt.wantNow {
			t.Errorf("%s: took %g leaving %g, want %g leaving %g", tt.name, got, s[Metals], tt.wantTaken, tt.wantNow)
		}
		if s[Metals] < 0 {
			t.Errorf("%s: stockpile negative", tt.name)
		}
	}
}
