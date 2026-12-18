package sim

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxBodyName is the longest body name, in characters.
const maxBodyName = 40

// RenameBody renames a body. With Random set, it rolls a new name and
// ignores Name. Renaming a system's first star renames the system too, and
// children with default names follow (see setName).
type RenameBody struct {
	Body   BodyID
	Name   string
	Random bool
}

func (c RenameBody) apply(w *World) error {
	if c.Body < 0 || int(c.Body) >= len(w.Bodies) {
		return fmt.Errorf("no body %d", c.Body)
	}
	name := strings.TrimSpace(c.Name)
	if c.Random {
		name = w.randomName(w.nameTaken)
	}
	if err := checkName(name); err != nil {
		return err
	}
	if !strings.EqualFold(name, w.Bodies[c.Body].Name) && w.nameTaken(name) {
		return fmt.Errorf("%s is already a name", name)
	}
	w.setName(c.Body, name)
	return nil
}

// setName names body id, its colony and, for a system's first star, the
// system. Children still named by the default pattern after the old name
// ("Old b", "Old asteroid belt", "Old b I") follow: "New b" and so on,
// unless that name is taken.
func (w *World) setName(id BodyID, name string) {
	b := &w.Bodies[id]
	old := b.Name
	b.Name = name
	if col := w.ColonyAt(id); col != nil {
		col.Name = name // a colony carries its body's name
	}
	if int(b.System) < len(w.Systems) {
		if sys := &w.Systems[b.System]; sys.Generated && sys.FirstBody == id {
			sys.Name = name
		}
	}
	for i := range w.Bodies {
		ch := &w.Bodies[i]
		if ch.Parent != id || ch.ID == id {
			continue
		}
		suffix, ok := strings.CutPrefix(ch.Name, old+" ")
		if !ok {
			continue
		}
		// Exact match: default names such as "X b" and the companion "X B"
		// differ only in case.
		n := name + " " + suffix
		taken := slices.ContainsFunc(w.Bodies, func(b Body) bool { return b.Name == n }) ||
			slices.ContainsFunc(w.Systems, func(s System) bool { return s.Name == n })
		if utf8.RuneCountInString(n) <= maxBodyName && !taken {
			w.setName(ch.ID, n)
		}
	}
}

// checkName checks a new body name.
func checkName(name string) error {
	switch {
	case name == "":
		return fmt.Errorf("a name cannot be empty")
	case utf8.RuneCountInString(name) > maxBodyName:
		return fmt.Errorf("a name is at most %d characters", maxBodyName)
	}
	return nil
}

// nameTaken reports whether a body or a system has name, in any case.
func (w *World) nameTaken(name string) bool {
	return slices.ContainsFunc(w.Bodies, func(b Body) bool { return strings.EqualFold(b.Name, name) }) ||
		slices.ContainsFunc(w.Systems, func(s System) bool { return strings.EqualFold(s.Name, name) })
}

var nameSyllables = []string{
	"a", "an", "ar", "bel", "bra", "cor", "da", "del", "dor", "e", "el", "fen",
	"ga", "hal", "i", "is", "ka", "kel", "lan", "li", "lys", "ma", "mar", "mi",
	"na", "nor", "o", "on", "pe", "qua", "ra", "ri", "sa", "sel", "ta", "tal",
	"the", "to", "u", "ul", "va", "ve", "vin", "wy", "xa", "ya", "zen", "zo",
}

// randomName rolls a name of two or three syllables for which taken is
// false.
func (w *World) randomName(taken func(string) bool) string {
	r := w.rand()
	for {
		var sb strings.Builder
		for range 2 + r.IntN(2) {
			sb.WriteString(nameSyllables[r.IntN(len(nameSyllables))])
		}
		s := []rune(sb.String())
		s[0] = unicode.ToUpper(s[0])
		if name := string(s); len(s) >= 4 && !taken(name) {
			return name
		}
	}
}
