package sim

import (
	"fmt"
	"math"
)

// Effects of Military technologies beyond ship weapons and armor. See
// docs/design/ships.md#military-technologies.
const (
	troopTraining = 0.5 // strength added to landing troops by the boarding doctrine
	jammingMax    = 0.5 // most of an enemy fleet's damage that ECM suites stop
	mineDamage    = 250 // damage points one minefield deals

	bombardSoldiers  = 10  // garrison soldiers killed per firepower point per day
	bombardCivilians = 100 // other people killed per firepower point per day
	bombardRelation  = 1   // relation lost with the victims per day
	bombardOthers    = 0.2 // relation lost with every other polity met per day
	bombardLoyalty   = 0.1 // loyalty labor and the clergy lose per day

	blockadePrepared = 10 // stability lost by a blockaded colony with distributed command

	navyFirepower = 0.25 // ship firepower added by a standing navy
	navyMilitary  = 10   // the military's satisfaction target gained with it
	navyIndustry  = 0.05 // industry output lost with it

	deterrenceFirepower = 1000 // points our ships need for deterrence to work
	deterrenceWar       = 0.25 // share of war declarations left then
	deterrenceRelation  = 5    // points relations with aliens settle lower

	mobilizationShips     = 1.0  // ship construction speed added by total mobilization
	mobilizationIndustry  = 0.25 // industry output added by it
	mobilizationStability = 15   // stability lost with it
	mobilizationRation    = 0.5  // share of the consumer goods they want that people get

	fortressIntercept = 5 // defense installations one orbital fortress counts as against an impactor
)

// emplacement is a facility type that fights fleets.
type emplacement struct {
	Type   FacilityType
	Name   string  // with its article, for events
	Attack float64 // firepower points
	HP     float64 // damage that destroys one
}

// emplacements lists them in the order enemy fire hits them.
var emplacements = [...]emplacement{
	{OrbitalFortress, "an orbital fortress", 500, 10000},
	{LaserBattery, "a planetary laser battery", 200, 500},
	{Defense, "a defense installation", defenseAttack, defenseHP},
}

// emplacementDamage returns the damage c's emplacements of type t have
// taken since the last one fell, points.
func (c *Colony) emplacementDamage(t FacilityType) *float64 {
	switch t {
	case OrbitalFortress:
		return &c.FortressDamage
	case LaserBattery:
		return &c.LaserDamage
	}
	return &c.DefenseDamage
}

// emplacementAttack returns the firepower of colony c's emplacements,
// before the technology factor. Only defense installations are run by the
// military faction and suffer from decadence.
func (w *World) emplacementAttack(c *Colony) float64 {
	sum := 0.0
	for _, e := range emplacements {
		a := e.Attack * float64(c.Count(e.Type, 0))
		if e.Type == Defense {
			a *= 1 - decadenceDefense*c.Decadence
			if !w.Research.Known[TechDistributedCommand] {
				a *= w.LoyaltyOutput(MilitaryFaction)
			}
		}
		sum += a
	}
	return sum
}

// navyFactor multiplies the firepower of the player's ships under a
// standing navy.
func (w *World) navyFactor() float64 {
	if w.policyOn(PolicyNavy) {
		return 1 + navyFirepower
	}
	return 1
}

// ShipFirepower returns the firepower of the player's ship s at full
// power, with technology and policies.
func (w *World) ShipFirepower(s *Ship) float64 {
	return s.Stats.Attack * w.PlayerFactor() * w.navyFactor()
}

// jamming returns the share of enemy fleets' damage that the ECM suites of
// ships stop. Each suite stops its share of what the others let through.
func (w *World) jamming(ships []*Ship) float64 {
	through := 1.0
	for _, s := range ships {
		through *= 1 - s.Stats.Jamming*w.ShipPower(s)
	}
	return min(1-through, jammingMax)
}

// mineFleet sets off the minefields of a player colony where fleet f has
// just arrived, one after another until the fleet is destroyed.
func (w *World) mineFleet(f *Fleet) {
	c := w.ColonyAt(f.Body)
	if c == nil || c.Owner != 0 || !w.atWar(f) {
		return
	}
	used := min(c.Count(Minefield, 0), int(math.Ceil(f.HP/mineDamage)))
	if used == 0 {
		return
	}
	c.addFacilities(Minefield, 0, -used)
	dealt := min(f.HP, float64(used)*mineDamage)
	f.HP -= dealt
	w.polity(f.Polity).Lost += dealt
	if f.HP <= 0 {
		w.event(EventCombat, c.ID, false, "%s: mines destroyed a %s", c.Name, f.Name)
	} else {
		w.event(EventCombat, c.ID, false, "%s: mines dealt %.0f damage to a %s", c.Name, dealt, f.Name)
	}
}

// troopFactor multiplies the strength of the player's landing troops.
func (w *World) troopFactor() float64 {
	f := w.PlayerFactor()
	if w.Research.Known[TechMarineCorps] {
		f *= 1 + troopTraining
	}
	return f
}

// CanBombard reports why ship s cannot be ordered to bombard, or nil.
func (w *World) CanBombard(s *Ship) error {
	switch {
	case !w.Research.Known[TechKineticBombardment]:
		return fmt.Errorf("orbital bombardment needs a technology first")
	case s.Stats.Attack == 0:
		return fmt.Errorf("%s has no weapons", s.Name)
	}
	return nil
}

// SetBombard orders a ship to bombard enemy colonies it orbits, or to stop.
type SetBombard struct {
	Ship ShipID
	On   bool
}

func (c SetBombard) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if c.On {
		if err := w.CanBombard(s); err != nil {
			return err
		}
	}
	s.Bombard = c.On
	return nil
}

// bombard runs a day of orbital bombardment on colony c, if ships ordered
// to do so orbit it, and reports whether there was any.
func (w *World) bombard(c *Colony) bool {
	if c.Owner == 0 || !w.polity(c.Owner).War || w.hostileAt(c.Body) || (c.Population() == 0 && garrison(c) == 0) {
		return false
	}
	fire := 0.0 // firepower points
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Bombard && s.Trip == nil && s.Body == c.Body && w.CanBombard(s) == nil {
			fire += w.ShipFirepower(s) * w.ShipPower(s)
		}
	}
	if fire == 0 {
		return false
	}
	if c.GarrisonLoss == 0 {
		w.event(EventCombat, c.ID, false, "Our ships bombard %s", c.Name)
	}
	soldiers := min(garrison(c), bombardSoldiers*fire)
	c.GarrisonLoss += soldiers
	c.takePeople(int64(math.Round(soldiers)))
	c.kill(int64(bombardCivilians * fire))

	for i := range w.Polities {
		p := &w.Polities[i]
		switch {
		case p.ID == c.Owner:
			p.Relation = max(-100, p.Relation-bombardRelation)
		case p.Contact == Contacted:
			p.Relation = max(-100, p.Relation-bombardOthers)
		}
	}
	if p := &w.Politics; p.Active() {
		for _, k := range []FactionKind{Labor, Clergy} {
			p.Factions[k].Loyalty = max(0, p.Factions[k].Loyalty-bombardLoyalty)
		}
	}
	return true
}

// Deterred reports whether our ships are strong enough for the deterrence
// policy to work.
func (w *World) Deterred() bool {
	sum := 0.0
	for i := range w.Ships {
		sum += w.ShipFirepower(&w.Ships[i])
	}
	return sum >= deterrenceFirepower
}

// policyFactor returns what the policies multiply modifier m by.
func (w *World) policyFactor(m Modifier) float64 {
	f := 1.0
	switch m {
	case ModIndustry:
		if w.policyOn(PolicyNavy) {
			f *= 1 - navyIndustry
		}
		if w.policyOn(PolicyMobilization) {
			f *= 1 + mobilizationIndustry
		}
	case ModShipbuilding:
		if w.policyOn(PolicyMobilization) {
			f *= 1 + mobilizationShips
		}
	}
	return f
}

// goodsRation is the share of the consumer goods they want that colony c's
// people may take from stock.
func (w *World) goodsRation(c *Colony) float64 {
	if c.Owner == 0 && w.policyOn(PolicyMobilization) {
		return mobilizationRation
	}
	return 1
}
