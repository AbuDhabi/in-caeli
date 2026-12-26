package sim

// Deeds with a political price beside the policies. See
// docs/design/politics.md#other-deeds-with-a-political-price.
const (
	bombardLoyalty  = 0.1 // loyalty lost on each world per day of bombarding people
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

// bombedPeople lowers the loyalty of every world but the capital after a day
// of bombarding people.
func (w *World) bombedPeople() { w.disloyal(bombardLoyalty) }

// disloyal lowers the loyalty of every world but the capital at once.
func (w *World) disloyal(points float64) {
	capital := w.Capital()
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c != capital && c.Population() > 0 {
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
