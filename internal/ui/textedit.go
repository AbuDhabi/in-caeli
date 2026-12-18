package ui

import (
	"slices"
	"unicode"
)

// EditKey is a key that edits text or moves the caret.
type EditKey int

const (
	KeyLeft EditKey = iota
	KeyRight
	KeyHome
	KeyEnd
	KeyBackspace
	KeyDelete
	KeySelectAll
)

// TextInput is the keyboard input for text boxes in one Update.
type TextInput struct {
	Chars       []rune    // typed characters
	Keys        []EditKey // editing keys pressed or repeated this Update
	Shift, Ctrl bool      // held
}

// Key repeat timing in Updates (60 per second): the first repeat after
// 400 ms, then 30 repeats a second.
const (
	repeatDelay    = 24
	repeatInterval = 2
)

// KeyRepeats reports whether a key held for d Updates (as
// inpututil.KeyPressDuration counts them) fires in this Update.
func KeyRepeats(d int) bool {
	return d == 1 || d >= repeatDelay && (d-repeatDelay)%repeatInterval == 0
}

// TextEdit is the caret and selection of a one-line text box. Positions
// count runes. The selection runs between Anchor and Caret.
type TextEdit struct {
	Caret, Anchor int
	drag          bool // the mouse is selecting
	blink         int  // Updates since the caret last moved
}

// Reset puts the caret at the end of s with nothing selected.
func (e *TextEdit) Reset(s string) {
	n := len([]rune(s))
	*e = TextEdit{Caret: n, Anchor: n}
}

// CaretVisible reports whether the blinking caret is shown.
func (e *TextEdit) CaretVisible() bool { return e.blink/30%2 == 0 }

// Selection returns the selected rune range, start <= end.
func (e *TextEdit) Selection() (start, end int) {
	return min(e.Caret, e.Anchor), max(e.Caret, e.Anchor)
}

// Update edits s, shown in the focused text box r, with the keys in t and
// the mouse in in. The result has at most maxRunes runes, and only typed
// runes that accept allows (nil allows all printable runes) are inserted.
func (p *Painter) EditText(e *TextEdit, r Rect, s string, in Input, t TextInput, maxRunes int, accept func(rune) bool) string {
	rs := []rune(s)
	x := r.X + p.Pad()
	width := func(s string) float64 { w, _ := p.Measure(s); return w }
	old := *e
	switch {
	case in.Pressed && r.Contains(in.X, in.Y):
		e.Caret = RuneAt(rs, in.X-x, width)
		if !t.Shift {
			e.Anchor = e.Caret
		}
		e.drag = true
	case e.drag && in.Held:
		e.Caret = RuneAt(rs, in.X-x, width)
	default:
		e.drag = false
	}
	rs = e.Edit(rs, t, maxRunes, accept)
	if e.Caret != old.Caret || e.Anchor != old.Anchor || len(t.Chars) > 0 || len(t.Keys) > 0 {
		e.blink = 0
	} else {
		e.blink++
	}
	return string(rs)
}

// Edit applies the keys and characters in t to rs and returns the result.
func (e *TextEdit) Edit(rs []rune, t TextInput, maxRunes int, accept func(rune) bool) []rune {
	rs = slices.Clone(rs)
	e.Caret, e.Anchor = min(max(e.Caret, 0), len(rs)), min(max(e.Anchor, 0), len(rs))
	for _, k := range t.Keys {
		rs = e.key(rs, k, t.Shift, t.Ctrl)
	}
	var ins []rune
	for _, r := range t.Chars {
		if r >= ' ' && r != 0x7f && (accept == nil || accept(r)) {
			ins = append(ins, r)
		}
	}
	if len(ins) > 0 {
		rs = e.deleteSelection(rs)
		ins = ins[:min(len(ins), max(0, maxRunes-len(rs)))]
		rs = slices.Insert(rs, e.Caret, ins...)
		e.Caret += len(ins)
		e.Anchor = e.Caret
	}
	return rs
}

func (e *TextEdit) key(rs []rune, k EditKey, shift, ctrl bool) []rune {
	start, end := e.Selection()
	move := func(to int) {
		e.Caret = to
		if !shift {
			e.Anchor = to
		}
	}
	switch k {
	case KeyLeft:
		switch {
		case ctrl:
			move(wordLeft(rs, e.Caret))
		case start != end && !shift:
			move(start)
		default:
			move(max(e.Caret-1, 0))
		}
	case KeyRight:
		switch {
		case ctrl:
			move(wordRight(rs, e.Caret))
		case start != end && !shift:
			move(end)
		default:
			move(min(e.Caret+1, len(rs)))
		}
	case KeyHome:
		move(0)
	case KeyEnd:
		move(len(rs))
	case KeySelectAll:
		e.Anchor, e.Caret = 0, len(rs)
	case KeyBackspace, KeyDelete:
		if start == end {
			switch {
			case k == KeyBackspace && ctrl:
				start = wordLeft(rs, e.Caret)
			case k == KeyBackspace:
				start = max(e.Caret-1, 0)
			case ctrl:
				end = wordRight(rs, e.Caret)
			default:
				end = min(e.Caret+1, len(rs))
			}
		}
		rs = slices.Delete(rs, start, end)
		e.Caret, e.Anchor = start, start
	}
	return rs
}

func (e *TextEdit) deleteSelection(rs []rune) []rune {
	start, end := e.Selection()
	e.Caret, e.Anchor = start, start
	return slices.Delete(rs, start, end)
}

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// wordLeft returns the start of the word before rune i of rs.
func wordLeft(rs []rune, i int) int {
	for i > 0 && !isWord(rs[i-1]) {
		i--
	}
	for i > 0 && isWord(rs[i-1]) {
		i--
	}
	return i
}

// wordRight returns the end of the word after rune i of rs.
func wordRight(rs []rune, i int) int {
	for i < len(rs) && !isWord(rs[i]) {
		i++
	}
	for i < len(rs) && isWord(rs[i]) {
		i++
	}
	return i
}

// RuneAt returns the caret position in rs nearest to x pixels from the
// start of the text, as width measures it.
func RuneAt(rs []rune, x float64, width func(string) float64) int {
	best, bestD := 0, x*x
	for i := 1; i <= len(rs); i++ {
		d := width(string(rs[:i])) - x
		if d*d < bestD {
			best, bestD = i, d*d
		}
	}
	return best
}
