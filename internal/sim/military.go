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
	interceptMax  = 0.5 // most of an enemy fleet's damage that ships' defenses intercept
	mineDamage    = 250 // damage points orbital minefields deal to a fleet that arrives

	bombardSoldiers  = 10  // garrison soldiers killed per firepower point per day
	bombardCivilians = 100 // other people killed per firepower point per day
	bombardRelation  = 1   // relation lost with the victims per day
	bombardOthers    = 0.2 // relation lost with every other polity met per day
	bombardLoyalty   = 0.1 // loyalty labor and the clergy lose per day

	blockadePrepared = 10 // stability lost by a blockaded colony with distributed command

	navyFirepower = 0.25 // ship firepower added by a standing navy

	deterrenceFirepower = 1000 // points our ships need for deterrence to work
	deterrenceWar       = 0.25 // share of war declarations left then
	deterrenceRelation  = 5    // points relations with aliens settle lower

	mobilizationStability = 15 // stability lost with it

	laserAttack   = 500  // firepower points of a defense laser
	laserHP       = 5000 // its hit points
	laserRegain   = 0.1  // share of them regained per day without an enemy in orbit
	fortressLaser = 3    // multiplier of both with orbital fortresses
)

// LaserHP returns the hit points of colony c's defense laser: undamaged,
// and what is left of them. At 0 it is silent, but not lost.
func (w *World) LaserHP(c *Colony) (full, left float64) {
	if !c.Has(DefenseLaser) {
		return 0, 0
	}
	full = laserHP * w.fortressFactor()
	return full, max(0, full-c.LaserDamage)
}

// fortressFactor multiplies the firepower and hit points of defense lasers
// with orbital fortresses.
func (w *World) fortressFactor() float64 {
	if w.Research.Known[TechOrbitalFortresses] {
		return fortressLaser
	}
	return 1
}

// laserFire returns the firepower of colony c's defense laser, before the
// technology factor; 0 once it is shot to pieces.
func (w *World) laserFire(c *Colony) float64 {
	if _, left := w.LaserHP(c); left == 0 {
		return 0
	}
	return laserAttack * w.fortressFactor() * w.moraleFactor(c)
}

// moraleFactor multiplies the strength of colony c's defense laser and
// garrison: decadence and a disloyal military take up to half each.
func (w *World) moraleFactor(c *Colony) float64 {
	f := 1 - decadenceDefense*c.Decadence
	if c.Owner == 0 && !w.Research.Known[TechDistributedCommand] {
		f *= w.LoyaltyOutput(MilitaryFaction)
	}
	return f
}

// navyFactor multiplies the firepower of the player's ships: technologies
// for ships alone, and a standing navy.
func (w *World) navyFactor() float64 {
	f := w.Modifier(ModFirepower)
	if w.policyOn(PolicyNavy) {
		f *= 1 + navyFirepower
	}
	return f
}

// ShipFirepower returns the firepower of the player's ship s at full
// power, with technology and policies.
func (w *World) ShipFirepower(s *Ship) float64 {
	return s.Stats.Attack * w.PlayerFactor() * w.navyFactor()
}

// intercepted returns how much of d damage an hour the defenses of ships
// stop: a fixed number of points, at most a share of interceptMax.
func (w *World) intercepted(ships []*Ship, d float64) float64 {
	stop := 0.0
	for _, s := range ships {
		stop += s.Stats.Intercept * w.ShipPower(s)
	}
	return min(stop, interceptMax*d)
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

// mineFleet has the orbital minefields around a fortified colony of the
// player's hit fleet f, which has just arrived.
func (w *World) mineFleet(f *Fleet) {
	c := w.ownAt(f.Body, func(c *Colony) bool { return c.Has(Fortifications) })
	if c == nil || !w.atWar(f) || !w.Research.Known[TechMinefields] {
		return
	}
	dealt := min(f.HP, mineDamage)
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
// to do so orbit it, and reports whether there was any. Of several enemy
// colonies at a body they hit the one the troops land on.
func (w *World) bombard(c *Colony) bool {
	if c != w.enemyAt(c.Body) || w.hostileAt(c.Body) || (c.Population() == 0 && w.garrison(c) == 0) {
		return false
	}
	fire := w.bombardFire(c)
	if fire == 0 {
		return false
	}
	if c.GarrisonLoss == 0 {
		w.event(EventCombat, c.ID, false, "Our ships bombard %s", c.Name)
	}
	soldiers := min(w.garrison(c), bombardSoldiers*fire)
	c.GarrisonLoss += soldiers
	c.takePeople(int64(math.Round(soldiers)))
	c.kill(int64(bombardCivilians * fire))
	if c.Machines > 0 {
		return true // nobody minds
	}

	for i := range w.Polities {
		p := &w.Polities[i]
		switch {
		case p.ID == c.Owner:
			p.Relation = max(-100, p.Relation-bombardRelation)
		case p.Contact == Contacted:
			p.Relation = max(-100, p.Relation-bombardOthers)
		}
	}
	w.bombardOutrage()
	return true
}

// bombardFire returns the firepower of the player's ships ordered to
// bombard at c.
func (w *World) bombardFire(c *Colony) float64 {
	fire := 0.0
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Bombard && s.Trip == nil && s.Body == c.Body && w.CanBombard(s) == nil {
			fire += w.ShipFirepower(s) * w.ShipPower(s)
		}
	}
	return fire
}

// bombardOutrage is what a day of bombing people costs at home.
func (w *World) bombardOutrage() {
	if p := &w.Politics; p.Active() {
		for _, k := range []FactionKind{Labor, Clergy} {
			p.Factions[k].Loyalty = max(0, p.Factions[k].Loyalty-bombardLoyalty)
		}
	}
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
