package ui

import "testing"

func TestTextEdit(t *testing.T) {
	keys := func(ks ...EditKey) TextInput { return TextInput{Keys: ks} }
	for _, tt := range []struct {
		name          string
		s             string
		caret, anchor int
		in            TextInput
		want          string
		wantC, wantA  int
	}{
		{"type at end", "ab", 2, 2, TextInput{Chars: []rune("cd")}, "abcd", 4, 4},
		{"type in middle", "ad", 1, 1, TextInput{Chars: []rune("bc")}, "abcd", 3, 3},
		{"control runes dropped", "", 0, 0, TextInput{Chars: []rune{'x', '\n', 0x7f}}, "x", 1, 1},
		{"type replaces selection", "hello", 1, 4, TextInput{Chars: []rune("EL")}, "hELo", 3, 3},
		{"backspace", "abc", 2, 2, keys(KeyBackspace), "ac", 1, 1},
		{"backspace at start", "abc", 0, 0, keys(KeyBackspace), "abc", 0, 0},
		{"delete", "abc", 1, 1, keys(KeyDelete), "ac", 1, 1},
		{"delete at end", "abc", 3, 3, keys(KeyDelete), "abc", 3, 3},
		{"backspace selection", "abcd", 3, 1, keys(KeyBackspace), "ad", 1, 1},
		{"delete selection", "abcd", 1, 3, keys(KeyDelete), "ad", 1, 1},
		{"repeated backspace", "abcd", 4, 4, keys(KeyBackspace, KeyBackspace, KeyBackspace), "a", 1, 1},
		{"multibyte backspace", "Žluť", 4, 4, keys(KeyBackspace), "Žlu", 3, 3},
		{"ctrl backspace", "Alpha Centauri", 14, 14, TextInput{Keys: []EditKey{KeyBackspace}, Ctrl: true}, "Alpha ", 6, 6},
		{"ctrl delete", "Alpha Centauri", 0, 0, TextInput{Keys: []EditKey{KeyDelete}, Ctrl: true}, " Centauri", 0, 0},
		{"left", "abc", 2, 2, keys(KeyLeft), "abc", 1, 1},
		{"left clamps", "abc", 0, 0, keys(KeyLeft), "abc", 0, 0},
		{"right clamps", "abc", 3, 3, keys(KeyRight), "abc", 3, 3},
		{"left collapses selection", "abcd", 3, 1, keys(KeyLeft), "abcd", 1, 1},
		{"right collapses selection", "abcd", 1, 3, keys(KeyRight), "abcd", 3, 3},
		{"home end", "abc", 1, 1, keys(KeyHome), "abc", 0, 0},
		{"end", "abc", 1, 1, keys(KeyEnd), "abc", 3, 3},
		{"shift left selects", "abc", 3, 3, TextInput{Keys: []EditKey{KeyLeft, KeyLeft}, Shift: true}, "abc", 1, 3},
		{"shift home selects", "abc", 2, 2, TextInput{Keys: []EditKey{KeyHome}, Shift: true}, "abc", 0, 2},
		{"ctrl shift right", "ab cd", 0, 0, TextInput{Keys: []EditKey{KeyRight}, Ctrl: true, Shift: true}, "ab cd", 2, 0},
		{"ctrl left", "ab cd", 5, 5, TextInput{Keys: []EditKey{KeyLeft}, Ctrl: true}, "ab cd", 3, 3},
		{"select all then type", "abc", 1, 1, TextInput{Keys: []EditKey{KeySelectAll}, Chars: []rune("x")}, "x", 1, 1},
		{"stale caret clamped", "ab", 9, 9, keys(KeyBackspace), "a", 1, 1},
	} {
		e := TextEdit{Caret: tt.caret, Anchor: tt.anchor}
		got := string(e.Edit([]rune(tt.s), tt.in, 100, nil))
		if got != tt.want || e.Caret != tt.wantC || e.Anchor != tt.wantA {
			t.Errorf("%s: %q caret %d anchor %d, want %q %d %d", tt.name, got, e.Caret, e.Anchor, tt.want, tt.wantC, tt.wantA)
		}
	}
}

func TestTextEditLimits(t *testing.T) {
	digits := func(r rune) bool { return r >= '0' && r <= '9' }
	e := TextEdit{Caret: 1, Anchor: 1}
	if got := string(e.Edit([]rune("12"), TextInput{Chars: []rune("a3456")}, 4, digits)); got != "1342" || e.Caret != 3 {
		t.Errorf("got %q caret %d, want \"1342\" caret 3", got, e.Caret)
	}
	e = TextEdit{Caret: 0, Anchor: 4}
	if got := string(e.Edit([]rune("1234"), TextInput{Chars: []rune("98765")}, 4, digits)); got != "9876" {
		t.Errorf("replacing a selection at the limit: %q", got)
	}
}

func TestKeyRepeats(t *testing.T) {
	var fired []int
	for d := range 32 {
		if KeyRepeats(d) {
			fired = append(fired, d)
		}
	}
	want := []int{1, 24, 26, 28, 30}
	if len(fired) != len(want) {
		t.Fatalf("fired at %v, want %v", fired, want)
	}
	for i := range want {
		if fired[i] != want[i] {
			t.Fatalf("fired at %v, want %v", fired, want)
		}
	}
}

func TestRuneAt(t *testing.T) {
	width := func(s string) float64 { return 10 * float64(len([]rune(s))) } // 10 px a rune
	rs := []rune("aŽc")
	for _, tt := range []struct {
		x    float64
		want int
	}{{-5, 0}, {0, 0}, {4, 0}, {6, 1}, {14, 1}, {16, 2}, {29, 3}, {500, 3}} {
		if got := RuneAt(rs, tt.x, width); got != tt.want {
			t.Errorf("RuneAt(%g) = %d, want %d", tt.x, got, tt.want)
		}
	}
}

func TestWordBounds(t *testing.T) {
	for _, tt := range []struct {
		s           string
		i           int
		left, right int
	}{
		{"", 0, 0, 0},
		{"ab cd", 0, 0, 2},
		{"ab cd", 5, 3, 5},
		{"ab cd", 1, 0, 2},
		{"ab cd", 2, 0, 5},
		{"ab cd", 3, 0, 5},
		{"ab   cd", 4, 0, 7},
		{"Alpha-Centauri b", 6, 0, 14},
		{"Alpha-Centauri b", 16, 15, 16},
		{" ab ", 4, 1, 4},
		{"Žluť kůň", 8, 5, 8},
		{"Žluť kůň", 0, 0, 4},
		{"M⊕ x", 2, 0, 4},
	} {
		rs := []rune(tt.s)
		if got := wordLeft(rs, tt.i); got != tt.left {
			t.Errorf("wordLeft(%q, %d) = %d, want %d", tt.s, tt.i, got, tt.left)
		}
		if got := wordRight(rs, tt.i); got != tt.right {
			t.Errorf("wordRight(%q, %d) = %d, want %d", tt.s, tt.i, got, tt.right)
		}
	}
}
