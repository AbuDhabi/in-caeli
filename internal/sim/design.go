package sim

import (
	"encoding/json"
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
	if i := w.ClassIndex(c.Name); i >= 0 && w.classInUse(i) {
		return fmt.Errorf("a class named %s has ships built or queued", c.Name)
	}
	if err := c.validate(w); err != nil {
		return err
	}
	// Only new designs: classes saved before this rule can still be built.
	if n := w.FramesNeeded(c); c.Frames() < n {
		return fmt.Errorf("%s needs %d hull frames for its mass, has %d", c.Name, n, c.Frames())
	}
	return nil
}

// ClassIndex returns the index of the class named name, in any case, or -1.
func (w *World) ClassIndex(name string) int {
	return slices.IndexFunc(w.Classes, func(o ShipClass) bool { return strings.EqualFold(o.Name, name) })
}

// classInUse reports whether class i has ships, shipyard orders, or
// shipyard orders in transit.
func (w *World) classInUse(i int) bool {
	name := w.Classes[i].Name
	if slices.ContainsFunc(w.Ships, func(s Ship) bool { return s.Class == name }) {
		return true
	}
	for _, c := range w.Colonies {
		if slices.ContainsFunc(c.Queue, func(it BuildItem) bool { return it.Ship && it.Class == i }) {
			return true
		}
	}
	for _, o := range w.Orders {
		var a AddShipOrder
		if o.Type == typeName(a) && json.Unmarshal(o.Cmd, &a) == nil && a.Class == i {
			return true
		}
	}
	return false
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

// RetireClass hides a class from the shipyard list, or brings it back.
// Classes are never deleted: shipyard queues refer to them by index.
type RetireClass struct {
	Class   int
	Retired bool
}

func (c RetireClass) apply(w *World) error {
	if c.Class < 0 || c.Class >= len(w.Classes) {
		return fmt.Errorf("no ship class %d", c.Class)
	}
	w.Classes[c.Class].Retired = c.Retired
	return nil
}

// upgrades are the components a suggestion swaps for better ones once
// their technologies are known, best last.
var upgrades = [][]ComponentType{
	{CompThermalRocket, CompFusionDrive, CompPulsedFusionDrive, CompAntimatterDrive},
	{CompSurveySensors, CompSurveyTelescope},
	{CompInterceptors, CompCoilgun, CompLaser, CompShapedCharge, CompRailgun, CompParticleBeam, CompXRayLaser, CompKillVehicle},
	{CompWhipple, CompArmor, CompReactiveArmor, CompBoronNitrideArmor},
	{CompPassengerCabin, CompCryoBerths},
	{CompColonyModule, CompCryoColonyModule},
}

// best returns the best known component in t's upgrade line, or t.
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
// classes: each component swapped for the best known one in its line.
// Only designs that differ from every existing class and are valid are
// returned. This is the class design automation.
func (w *World) SuggestedClasses() []ShipClass {
	var out []ShipClass
	for _, cl := range w.Classes {
		if cl.Retired || !w.ClassAvailable(&cl) {
			continue
		}
		var parts []Part
		changed := false
		for _, p := range cl.Parts {
			b := w.best(p.Component)
			changed = changed || b != p.Component
			if i := slices.IndexFunc(parts, func(q Part) bool { return q.Component == b }); i >= 0 {
				parts[i].Count += p.Count
			} else {
				parts = append(parts, Part{b, p.Count})
			}
		}
		if !changed {
			continue
		}
		s := ShipClass{Name: nextMark(w, cl.Name), Parts: parts}
		s.fitCrew()
		w.fitPower(&s)
		w.fitFrames(&s)
		if w.hasParts(s.Parts) || slices.ContainsFunc(out, func(o ShipClass) bool { return samePart(o.Parts, s.Parts) }) {
			continue
		}
		if w.ValidateClass(&s) == nil {
			out = append(out, s)
		}
	}
	return out
}

// fitCrew adds crew quarters until the berths cover the crew: better
// components may need more hands.
func (c *ShipClass) fitCrew() {
	for st := c.Stats(); !st.Automated && st.Berths < st.Crew; st = c.Stats() {
		if i := slices.IndexFunc(c.Parts, func(p Part) bool { return p.Component == CompQuarters }); i >= 0 {
			c.Parts[i].Count++
		} else {
			c.Parts = append(c.Parts, Part{CompQuarters, 1})
		}
	}
}

// fitFrames adds the hull frames c lacks: better components may be heavier.
func (w *World) fitFrames(c *ShipClass) {
	if i := slices.IndexFunc(c.Parts, func(p Part) bool { return p.Component == CompHull }); i >= 0 {
		c.Parts[i].Count += max(0, w.FramesNeeded(c)-c.Frames())
	}
}

// hasParts reports whether an existing class has exactly these parts.
func (w *World) hasParts(parts []Part) bool {
	return slices.ContainsFunc(w.Classes, func(c ShipClass) bool { return samePart(c.Parts, parts) })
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
