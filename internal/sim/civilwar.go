package sim

import (
	"fmt"
	"math"
)

// Civil wars (human): a faction that is not in power rises against the
// government of a world. See docs/design/politics.md#civil-wars.
const (
	civilWarPeople    = 1e4   // people a world needs for one
	civilWarDecadence = 0.003 // chance a year at full decadence
	civilWarUnrest    = 0.1   // added at stability 0, with the square of how far it is below civilWarBelow
	civilWarBelow     = 50
	civilWarSpread    = 1         // each civil war on another world adds the whole chance again
	civilWarSpreadMax = 2         // most civil wars elsewhere that count
	civilWarPause     = 10 * Year // least time after one on that world

	// Share of the world that the rebels hold at first, times 0.75 to 1.25.
	rebelsAlways    = 0.1
	rebelsDecadence = 0.35 // added at full decadence
	rebelsUnrest    = 0.2  // added at stability 0
	rebelsMax       = 0.8

	civilWarRate   = 0.002  // strength lost per enemy strength per day
	civilWarFront  = 0.002  // share of the world a day that a side without an enemy takes
	civilWarDeaths = 0.0002 // share of the people killed a day while both sides hold half
	civilWarWreck  = 0.0005 // chance of each facility to be destroyed a day then

	civilWarStability = 20 // stability lost while it lasts
	switchLoyalty     = 25 // loyalty lost on every world when the player changes sides
	switchStability   = 5  // stability lost on every world then
)

// CivilWar is a war between the government of a colony and rebels of another
// faction.
type CivilWar struct {
	Faction       Faction // of the rebels
	Held          float64 // share of the colony and its people that the rebels hold
	Army, Marines float64 // soldiers trained here who joined them

	RobotArmy, RobotMarines float64 // soldiers of robot units built here that joined them
	Loss                    float64 // strength their militia lost since it last recovered
	Days                    int
	People                  int64 // before it began
}

// rebels returns the share of colony c that rebels hold.
func (c *Colony) rebels() float64 {
	if c.CivilWar == nil {
		return 0
	}
	return c.CivilWar.Held
}

// rebelMilitia returns the strength of the militia of the rebels at c without
// losses. Both sides hold fortifications.
func (w *World) rebelMilitia(c *Colony) float64 {
	return garrisonPeople * c.rebels() * float64(c.Population()) * w.citizen(c)
}

// RebelStrength returns the strength of the rebels at c with technology, which
// they have in common with us.
func (w *World) RebelStrength(c *Colony) float64 {
	cw, own := c.CivilWar, w.Prowess(c.Species) // they were trained here
	return (max(0, w.rebelMilitia(c)-cw.Loss) + landing(c, cw.Army*own+cw.RobotArmy, cw.Marines*own+cw.RobotMarines)*w.fort(c)) * w.defenderFactor(c)
}

// lowStability returns how far colony c is below civilWarBelow, 0 to 1.
func lowStability(c *Colony) float64 { return max(0, 1-c.Stability/civilWarBelow) }

// civilWarChance returns the chance of a civil war to begin at colony c, a
// year.
func (w *World) civilWarChance(c *Colony) float64 {
	if c.Owner != 0 || c.Silent != nil || c.Uprising != nil || c.CivilWar != nil || c.Population() < civilWarPeople || w.Time < c.NextCivilWar {
		return 0
	}
	others := 0
	for i := range w.Colonies {
		if o := &w.Colonies[i]; o.Owner == 0 && o.CivilWar != nil {
			others++
		}
	}
	low := lowStability(c)
	p := civilWarDecadence*c.Decadence + civilWarUnrest*low*low
	return p * float64(1+civilWarSpread*min(others, civilWarSpreadMax)) * unrestFactors[w.Unrest]
}

// civilWarRisk runs monthly: it rolls for a civil war at each colony.
func (w *World) civilWarRisk() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if p := w.civilWarChance(c); p > 0 && w.rand().Float64() < p/12 {
			first := rebelsAlways + rebelsDecadence*c.Decadence + rebelsUnrest*lowStability(c)
			w.startCivilWar(c, w.pretender(c, c.Faction), min(rebelsMax, first*(0.75+0.5*w.rand().Float64())))
		}
	}
}

// side is the soldiers of one kind of the government and of the rebels.
type side struct {
	ours   force
	rebels *float64
	size   float64 // of a unit
}

func (cw *CivilWar) sides(c *Colony) (list [numUnits]side) {
	for u, rebels := range [numUnits]*float64{&cw.Marines, &cw.Army, &cw.RobotMarines, &cw.RobotArmy} {
		list[u] = side{c.force(Unit(u)), rebels, Unit(u).Size()}
	}
	return list
}

// startCivilWar has faction f rise at colony c with share held of its people.
// As large a part of the units that were trained there joins it, in whole
// units: a broken one stays with the government (human).
func (w *World) startCivilWar(c *Colony, f Faction, held float64) {
	cw := &CivilWar{Faction: f, Held: held, People: c.Population()}
	for _, x := range cw.sides(c) {
		*x.rebels = math.Floor(held*(1-x.ours.offworld())**x.ours.n/x.size) * x.size
		x.ours.take(*x.rebels)
	}
	cw.Loss = held * c.GarrisonLoss
	c.GarrisonLoss -= cw.Loss
	c.CivilWar, c.DemandUntil = cw, 0
	w.event(EventWar, c.ID, false, "Civil war at %s: the %v rose against the %v in power and hold %.0f%% of the world", c.Name, f, c.Faction, 100*held)
}

// civilWarStep runs a day of the civil war at c, if there is one, and reports
// whether there was.
func (w *World) civilWarStep(c *Colony) bool {
	cw := c.CivilWar
	if cw == nil {
		return false
	}
	cw.Days++
	c.battle()
	c.GarrisonLoss = max(0, c.GarrisonLoss-recruitRate*w.fullMilitia(c))
	cw.Loss = max(0, cw.Loss-recruitRate*w.rebelMilitia(c))

	ours, theirs := w.GroundDefense(c), w.RebelStrength(c)
	if ours > 0 && theirs > 0 {
		w.loseDefenders(c, min(1, civilWarRate*theirs/ours))
		hit := min(1, civilWarRate*ours/theirs)
		militia := hit * max(0, w.rebelMilitia(c)-cw.Loss)
		cw.Loss += militia
		c.takePeople(int64(math.Round(militia)))
		for _, x := range cw.sides(c) {
			*x.rebels = fallen(*x.rebels, hit)
		}
	}
	fighting := 4 * cw.Held * (1 - cw.Held)
	c.kill(int64(civilWarDeaths * fighting * float64(c.Population())))
	w.wreck(c, civilWarWreck*fighting)
	if sum := ours + theirs; sum > 0 {
		cw.Held += civilWarFront * (theirs - ours) / sum
	}

	switch ours, theirs = w.GroundDefense(c), w.RebelStrength(c); {
	case c.Population() == 0:
		c.CivilWar = nil
	case cw.Held <= 0 || theirs < 1:
		w.rebelsLose(c)
	case cw.Held >= 1 || ours < 1:
		w.rebelsWin(c)
	}
	return true
}

// rebelsLose ends the civil war at c with what was before (human): the
// soldiers who joined the rebels return to their units.
func (w *World) rebelsLose(c *Colony) {
	cw := c.CivilWar
	c.CivilWar, c.NextCivilWar = nil, w.Time+civilWarPause
	for _, x := range cw.sides(c) {
		x.ours.add([]Origin{{c.ID, *x.rebels}})
	}
	c.GarrisonLoss += cw.Loss
	w.event(EventWarNews, c.ID, false, "%s: the government won the civil war after %d days; the %v stay in power. %s dead",
		c.Name, cw.Days, c.Faction, formatPeople(max(0, cw.People-c.Population())))
}

// rebelsWin makes c a new polity at war with the player (human). The soldiers
// of the government who are left there lay down their arms, and its robots are
// scrapped.
func (w *World) rebelsWin(c *Colony) {
	cw := c.CivilWar
	w.event(EventWarNews, c.ID, false, "%s: the %v won the civil war after %d days. %s dead",
		c.Name, cw.Faction, cw.Days, formatPeople(max(0, cw.People-c.Population())))
	c.comeHome(c.Army + c.Marines)
	c.standDown()
	c.CivilWar, c.Faction = nil, cw.Faction
	c.GarrisonLoss = cw.Loss
	for _, x := range cw.sides(c) {
		*x.ours.n = *x.rebels
	}
	w.rebellion(c)
}

// SwitchSides makes the rebels of the civil war at colony Colony its
// government, and the government the rebels (human). Each side keeps what it
// holds, and the soldiers trained there; those from elsewhere stay ours.
type SwitchSides struct{ Colony ColonyID }

func (c SwitchSides) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	cw := col.CivilWar
	if cw == nil {
		return fmt.Errorf("no civil war at %s", col.Name)
	}
	for _, x := range cw.sides(col) {
		n := math.Round((1 - x.ours.offworld()) * *x.ours.n)
		x.ours.take(n)
		x.ours.add([]Origin{{col.ID, *x.rebels}})
		*x.rebels = n
	}
	col.GarrisonLoss, cw.Loss = cw.Loss, col.GarrisonLoss
	col.Faction, cw.Faction = cw.Faction, col.Faction
	cw.Held = 1 - cw.Held
	col.Target = w.limited(col, col.Target)

	w.outrage(switchStability)
	w.disloyal(switchLoyalty)
	w.event(EventRegimeChange, col.ID, false, "%s: we recognized the %v as its government. The %v, who hold %.0f%% of the world, are rebels now",
		col.Name, col.Faction, cw.Faction, 100*cw.Held)
	return nil
}

func (c SwitchSides) target(*World) (ColonyID, ShipID) { return c.Colony, 0 }
