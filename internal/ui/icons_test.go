package ui

import "testing"

func TestSpans(t *testing.T) {
	measure := func(s string) float64 { return float64(len(s)) } // 1 px per byte
	line := "10 t " + string(IconRune(1)) + ", " + string(IconRune(5))
	got := spans(line, 2, measure, 3)
	want := []span{
		{text: "10 t ", icon: -1, x0: 0, x1: 5},
		{icon: 1, x0: 5, x1: 8},
		// IconRune(5) is not a known icon with n = 2, so it stays text.
		{text: ", " + string(IconRune(5)), icon: -1, x0: 8, x1: 13},
	}
	if len(got) != len(want) {
		t.Fatalf("spans %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("span %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if got := spans("", 2, measure, 3); len(got) != 0 {
		t.Errorf("empty line spans %+v", got)
	}
}
