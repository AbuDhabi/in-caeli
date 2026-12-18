package game

import (
	"math"
	"slices"
	"testing"
)

func TestPlaceLabels(t *testing.T) {
	tests := []struct {
		name string
		rs   []rect
		want []bool
	}{
		{"empty", nil, []bool{}},
		{"apart", []rect{{0, 0, 10, 10}, {20, 0, 10, 10}}, []bool{true, true}},
		{"overlap drops later", []rect{{0, 0, 10, 10}, {5, 5, 10, 10}}, []bool{true, false}},
		{"touching edges is not overlap", []rect{{0, 0, 10, 10}, {10, 0, 10, 10}}, []bool{true, true}},
		// The third overlaps only the dropped second, so it stays.
		{"dropped labels do not block", []rect{{0, 0, 10, 10}, {8, 0, 10, 10}, {16, 0, 10, 10}}, []bool{true, false, true}},
	}
	for _, tt := range tests {
		if got := placeLabels(tt.rs); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestHitTest(t *testing.T) {
	ts := []target{{100, 100, 5}, {110, 100, 2}, {300, 300, 50}}
	tests := []struct {
		name string
		x, y float64
		want int
	}{
		{"center", 100, 100, 0},
		{"nearest of two", 108, 100, 1},
		{"inside slop", 100, 112, 0},
		{"miss", 200, 200, -1},
		{"large body edge", 345, 300, 2},
	}
	for _, tt := range tests {
		if got := hitTest(ts, tt.x, tt.y, 8); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestRingHit(t *testing.T) {
	rings := []ring{
		{x: 0, y: 0, r: 100, half: 5},
		{x: 0, y: 0, r: 130, half: 2},
	}
	const slop = 6

	tests := []struct {
		name string
		x, y float64
		want int
	}{
		{"exactly on middle of ring 0", 100, 0, 0},
		{"just inside inner edge plus slop of ring 0", 90, 0, 0},
		{"just outside inner edge plus slop of ring 0", 88, 0, -1},
		{"center is a miss", 0, 0, -1},
		{"between rings nearer ring 1", 0, 122, 1},
		{"diagonal point on ring 1", 130 / math.Sqrt2, 130 / math.Sqrt2, 1},
		{"far away is a miss", 1000, 1000, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ringHit(rings, tt.x, tt.y, slop); got != tt.want {
				t.Errorf("ringHit(%v, %v, %v) = %d, want %d", tt.x, tt.y, slop, got, tt.want)
			}
		})
	}
}
