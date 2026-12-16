package game

import (
	"strconv"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/ui"
)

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

func TestFormatPercent(t *testing.T) {
	for _, tt := range []struct {
		v    float64
		want string
	}{{0, "0%"}, {1, "100%"}, {0.5, "50%"}, {0.0011, "0.11%"}, {0.0000396, "0.004%"}} {
		if got := formatPercent(tt.v); got != tt.want {
			t.Errorf("%g: %q, want %q", tt.v, got, tt.want)
		}
	}
}

func TestScrollRows(t *testing.T) {
	rows := make([]item, 10)
	for i := range rows {
		rows[i] = item{r: ui.Rect{Y: float64(i) * 10, H: 8}, text: strconv.Itoa(i)}
	}
	// Room for 4 rows (y 0 to 38): 3 rows and the hidden count.
	got, top := scrollRows(rows, 5, 38, 10)
	if top != 5 || len(got) != 4 || got[0].text != "5" || got[0].r.Y != 0 || got[3].text != "5 above, 2 below (scroll)" {
		t.Errorf("scrolled 5: top %g, %v", top, got)
	}
	if _, top := scrollRows(rows, 99, 38, 10); top != 7 {
		t.Errorf("scroll past the end: top %g, want 7", top)
	}
	if got, top := scrollRows(rows, 3, 1000, 10); len(got) != 10 || top != 0 {
		t.Error("all fit: should not scroll")
	}
}
