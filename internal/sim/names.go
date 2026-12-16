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
// ignores Name. Renaming a system's first star renames the system too.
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
	b := &w.Bodies[c.Body]
	b.Name = name
	if int(b.System) < len(w.Systems) {
		if sys := &w.Systems[b.System]; sys.Generated && sys.FirstBody == c.Body {
			sys.Name = name
		}
	}
	return nil
}

// RenameColony renames one of the player's colonies. With Random set, it
// rolls a new name and ignores Name. Colony names are unique among
// colonies; a colony may share its body's name.
type RenameColony struct {
	Colony ColonyID
	Name   string
	Random bool
}

func (c RenameColony) apply(w *World) error {
	if c.Colony < 0 || int(c.Colony) >= len(w.Colonies) || w.Colonies[c.Colony].Owner != 0 {
		return fmt.Errorf("no colony %d of yours", c.Colony)
	}
	taken := func(name string) bool {
		return slices.ContainsFunc(w.Colonies, func(o Colony) bool { return o.ID != c.Colony && strings.EqualFold(o.Name, name) })
	}
	name := strings.TrimSpace(c.Name)
	if c.Random {
		name = w.randomName(func(n string) bool { return taken(n) || w.nameTaken(n) })
	}
	if err := checkName(name); err != nil {
		return err
	}
	if taken(name) {
		return fmt.Errorf("a colony named %s exists", name)
	}
	w.Colonies[c.Colony].Name = name
	return nil
}

// checkName checks a new body or colony name.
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
