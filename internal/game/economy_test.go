package game

import "testing"

func TestFormatNumber(t *testing.T) {
	for _, tt := range []struct {
		v    float64
		want string
	}{{0, "0"}, {999, "999"}, {1000, "1,000"}, {1234567.6, "1,234,568"}, {-45000, "-45,000"}} {
		if got := formatNumber(tt.v); got != tt.want {
			t.Errorf("formatNumber(%g) = %q, want %q", tt.v, got, tt.want)
		}
	}
}
