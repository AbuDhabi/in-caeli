package sim

// Deeds with a political price beside the policies. See
// docs/design/politics.md#other-deeds-with-a-political-price.
const (
	bombardOutrage  = 0.1 // loyalty that outrage costs each world for a day of bombarding people
	outrageMax      = 20  // the most it costs (human: a cap)
	outrageHawks    = 0.5 // of both on worlds that xenophobes or militarists rule (human: less and slower)
	outrageFade     = 5   // points a year by which it fades
	scuttlePeople   = 10  // people aboard a scuttled ship per point of stability lost
	scuttleMin      = 2   // points lost if anyone is aboard
	scuttleMax      = 20
	biosphereMax    = 3  // most points for protected or exploited biospheres, 1 each
	biosphereKilled = 10 // stability lost by destroying one
)

// outrage lowers the stability of every world of the player's at once.
func (w *World) outrage(points float64) {
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c.Population() > 0 {
			c.Stability = max(0, c.Stability-points)
		}
	}
}

// bombedPeople outrages every world of the player's after a day of bombarding
// people, by the given share of what bombarding everything costs. That is a part
// of their loyalty target.
func (w *World) bombedPeople(share float64) {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Population() == 0 {
			continue
		}
		f := 1.0
		if c.Faction == Xenophobes || c.Faction == Militarists {
			f = outrageHawks
		}
		if c.Outrage < f*outrageMax { // more is from before a coup
			c.Outrage = min(f*outrageMax, c.Outrage+f*share*bombardOutrage)
		}
	}
}

// disloyal lowers the loyalty of every world of the player's at once.
func (w *World) disloyal(points float64) {
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c.Population() > 0 {
			c.Loyalty = max(0, c.Loyalty-points)
		}
	}
}

// ScuttleAnger returns the stability every world loses when a ship is
// scuttled with people aboard.
func ScuttleAnger(people int64) float64 {
	if people <= 0 {
		return 0
	}
	return min(max(float64(people)/scuttlePeople, scuttleMin), scuttleMax)
}

// biospheres returns how many biospheres the player protects and exploits.
func (w *World) biospheres() (protected, exploited int) {
	for i := range w.Surveys {
		switch w.Surveys[i].Policy {
		case BioProtect:
			protected++
		case BioExploit:
			if c := w.SurfaceColony(BodyID(i)); c != nil && c.Owner == 0 {
				exploited++
			}
		}
	}
	return protected, exploited
}
