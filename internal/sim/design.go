package sim

import (
	"fmt"
	"slices"
	"strings"
)

// Ship class design. See docs/design/ships.md#ship-design.

// maxClassName is the longest class name, in characters.
const maxClassName = 40

// ValidateClass reports why class c cannot be saved, or nil. A class
// with c's name (any case) is overwritten, which needs it to have no ships
// built or queued (see ClassIndex).
func (w *World) ValidateClass(c *ShipClass) error {
	if n := len([]rune(c.Name)); n > maxClassName {
		return fmt.Errorf("class name is longer than %d characters", maxClassName)
	}
	if i := w.ClassIndex(c.Name); i >= 0 && w.ClassInUse(i) {
		return fmt.Errorf("a class named %s has ships built or queued", c.Name)
	}
	return c.validate(w)
}

// ClassIndex returns the index of the class named name, in any case, or -1.
func (w *World) ClassIndex(name string) int {
	return slices.IndexFunc(w.Classes, func(o ShipClass) bool { return strings.EqualFold(o.Name, name) })
}

// ClassInUse reports whether class i has ships or orders to build some, also
// in what is known of a queue out of contact.
func (w *World) ClassInUse(i int) bool {
	name := w.Classes[i].Name
	if slices.ContainsFunc(w.Ships, func(s Ship) bool { return s.Class == name }) {
		return true
	}
	return slices.ContainsFunc(w.queues(), func(q []BuildItem) bool {
		return slices.ContainsFunc(q, func(it BuildItem) bool { return it.Ship && it.Class == i })
	})
}

// queues returns every project queue, with those last known of ships and
// colonies out of contact.
func (w *World) queues() (qs [][]BuildItem) {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if qs = append(qs, c.Queue); c.Silent != nil {
			qs = append(qs, c.Silent.Known.Queue)
		}
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if qs = append(qs, s.Queue); s.Silent != nil {
			qs = append(qs, s.Silent.Known.Queue)
		}
	}
	return qs
}

// dropRetired deletes the retired classes that are not in use (human). It runs
// daily and when a class is retired.
func (w *World) dropRetired() {
	for i := len(w.Classes) - 1; i >= 0; i-- {
		if !w.Classes[i].Retired || w.ClassInUse(i) {
			continue
		}
		w.Dropped = append(w.Dropped, w.Classes[i].Parts)
		w.Classes = slices.Delete(w.Classes, i, i+1)
		for _, q := range w.queues() {
			for j := range q {
				if q[j].Ship && q[j].Class > i {
					q[j].Class--
				}
			}
		}
	}
}

// AddClass saves a ship class design, overwriting an unused class of the
// same name in place, so shipyard queues keep their indices.
type AddClass struct{ Class ShipClass }

func (c AddClass) apply(w *World) error {
	cl := ShipClass{Name: strings.TrimSpace(c.Class.Name), Parts: slices.Clone(c.Class.Parts)}
	if err := w.ValidateClass(&cl); err != nil {
		return err
	}
	if i := w.ClassIndex(cl.Name); i >= 0 {
		w.Classes[i] = cl
	} else {
		w.Classes = append(w.Classes, cl)
	}
	return nil
}

// RetireClass hides a class from the shipyard list, or brings it back. One
// that is not in use is deleted, see dropRetired.
type RetireClass struct {
	Class   int
	Retired bool
}

func (c RetireClass) apply(w *World) error {
	if c.Class < 0 || c.Class >= len(w.Classes) {
		return fmt.Errorf("no ship class %d", c.Class)
	}
	w.Classes[c.Class].Retired = c.Retired
	w.dropRetired()
	return nil
}

// upgrades are the lines of modules in which a suggestion swaps one for a
// better one once its technology is known, best last.
var upgrades = [][]ComponentType{
	{CompThermalRocket, CompFusionDrive, CompPulsedFusionDrive, CompAntimatterDrive},
	{CompWarpDrive, CompTunedWarpDrive, CompShapedWarpDrive, CompLatticeWarpDrive},
	{CompColony, CompCryoColony},
	{CompPassenger, CompCryoPassenger},
	{CompTroopBay, CompCryoTroopBay},
	{CompInterceptors, CompCoilgun, CompLaser, CompShapedCharge, CompRailgun, CompParticleBeam, CompXRayLaser, CompKillVehicle},
	{CompArmor, CompReactiveArmor, CompHeatSinkArmor, CompBoronNitrideArmor},
	{CompWhipple, CompPointDefense, CompMagneticShield},
}

// best returns the best known module in t's upgrade line, or t.
func (w *World) best(t ComponentType) ComponentType {
	for _, line := range upgrades {
		if !slices.Contains(line, t) {
			continue
		}
		for i := len(line) - 1; i >= 0; i-- {
			if w.ComponentAvailable(line[i]) {
				return line[i]
			}
		}
	}
	return t
}

// SuggestedClasses returns upgraded versions of the player's active
// classes: each module swapped for the best known one in its line.
// Only designs that differ from every existing or deleted class and are valid are
// returned. This is the class design automation.
func (w *World) SuggestedClasses() []ShipClass {
	var out []ShipClass
	for _, cl := range w.Classes {
		if cl.Retired || !w.ClassAvailable(&cl) {
			continue
		}
		s := ShipClass{Name: nextMark(w, cl.Name)}
		changed := false
		for _, p := range cl.Parts {
			b := w.best(p.Component)
			changed = changed || b != p.Component
			s.Set(b, s.Count(b)+p.Count)
		}
		if !changed {
			continue
		}
		w.fit(&s)
		if w.hasParts(s.Parts) || slices.ContainsFunc(out, func(o ShipClass) bool { return samePart(o.Parts, s.Parts) }) {
			continue
		}
		if w.ValidateClass(&s) == nil {
			out = append(out, s)
		}
	}
	return out
}

// fit adds the crew quarters and nuclear reactors class c lacks, since better
// modules may need more hands and power, and sets its hulls and automation.
// Each can need more of the others, so it repeats until nothing changes.
func (w *World) fit(c *ShipClass) {
	for {
		before := slices.Clone(c.Parts)
		w.FitStructure(c, true, true)
		if st := c.Stats(); !st.Automated && st.Berths < st.Crew {
			c.Set(CompQuarters, c.Count(CompQuarters)+1)
		}
		st := c.Stats()
		if use, nuclear, solar := w.Power(&st); nuclear+solar < use {
			c.Set(CompReactor, c.Count(CompReactor)+1)
		}
		if samePart(before, c.Parts) {
			return
		}
	}
}

// hasParts reports whether an existing or deleted class has exactly these parts.
func (w *World) hasParts(parts []Part) bool {
	return slices.ContainsFunc(w.Dropped, func(p []Part) bool { return samePart(p, parts) }) ||
		slices.ContainsFunc(w.Classes, func(c ShipClass) bool { return samePart(c.Parts, parts) })
}

func samePart(a, b []Part) bool {
	count := func(ps []Part) [NumComponents]int {
		var n [NumComponents]int
		for _, p := range ps {
			n[p.Component] += p.Count
		}
		return n
	}
	return count(a) == count(b)
}

// nextMark returns "<name> Mk N" for the first N that no class uses.
func nextMark(w *World, name string) string {
	if i := strings.Index(name, " Mk "); i >= 0 {
		name = name[:i]
	}
	for n := 2; ; n++ {
		s := fmt.Sprintf("%s Mk %d", name, n)
		if !slices.ContainsFunc(w.Classes, func(c ShipClass) bool { return c.Name == s }) {
			return s
		}
	}
}

// designAutomation runs monthly: in Automatic mode it adds the suggested
// classes. Advised mode only shows them on the designer.
func (w *World) designAutomation() {
	if w.DesignAuto != Automatic {
		return
	}
	for _, c := range w.SuggestedClasses() {
		if (AddClass{Class: c}).apply(w) == nil {
			w.event(EventShipBuilt, -1, true, "New ship class designed: %s", c.Name)
		}
	}
}

// SetDesignMode sets the class design automation mode.
type SetDesignMode struct{ Mode AutoMode }

func (c SetDesignMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.DesignAuto = c.Mode
	return nil
}
