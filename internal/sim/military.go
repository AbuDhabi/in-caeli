package sim

import (
	"fmt"
	"math"
)

// Effects of Military technologies beyond ship weapons and armor. See
// docs/design/ships.md#conflict.
const (
	troopTraining = 0.5 // strength added to landing troops by the boarding doctrine
	jammingMax    = 0.5 // most of the shots and missiles that ECM suites make miss
	interceptMax  = 0.8 // most of the missiles that a side's defenses intercept
	mineDamage    = 250 // damage points orbital minefields deal to a fleet that arrives

	bombardWorld     = 2e5 // firepower points for a day that would lay waste to all of a world like Earth
	bombardHabitat   = 2e4 // and to a habitat for habitatPeople
	bombardPeople    = 0.1 // share of the people killed, over the share of the soldiers
	bombardDefenses  = 3   // chance to destroy a defense, over that of other facilities
	bombardKinetic   = 2   // multiplier of it all with kinetic bombardment (human)
	bombardSoldiers  = 10  // least garrison strength killed on a world per firepower point per day
	bombardCivilians = 100 // least other people killed there
	bombardRelation  = 1   // relation lost with the victims per day
	bombardOthers    = 0.2 // relation lost with every other polity met per day

	blockadePrepared = 10 // stability lost by a blockaded colony with distributed command

	navyFirepower = 0.25 // ship firepower added by a standing navy

	deterrenceFirepower = 1000 // points our ships need for deterrence to work
	deterrenceWar       = 0.25 // share of war declarations left then
	deterrenceRelation  = 5    // points relations with aliens settle lower

	laserAttack   = 500  // firepower points of a defense laser
	laserHP       = 5000 // its hit points
	laserRange    = 2e8  // m
	laserShots    = 10   // shots its firepower is split into, which hit or miss each
	laserRegain   = 0.1  // share of them regained per day without an enemy in orbit
	fortressLaser = 3    // multiplier of both with orbital fortresses
)

// LaserHP returns the hit points of colony c's defense laser: undamaged,
// and what is left of them. At 0 it is silent, but not lost.
func (w *World) LaserHP(c *Colony) (full, left float64) {
	if !c.Has(DefenseLaser) {
		return 0, 0
	}
	full = laserHP * w.fortressFactor(c)
	return full, max(0, full-c.LaserDamage)
}

// fortressFactor multiplies the firepower and hit points of colony c's defense
// laser with orbital fortresses.
func (w *World) fortressFactor(c *Colony) float64 {
	if c.Owner == 0 && w.Research.Known[TechOrbitalFortresses] {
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
	return laserAttack * w.fortressFactor(c) * w.moraleFactor(c)
}

// moraleFactor multiplies the strength of colony c's defense laser and
// garrison: decadence takes up to half.
func (w *World) moraleFactor(c *Colony) float64 {
	return 1 - decadenceDefense*c.Decadence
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

// interception returns how many damage points of missiles an hour the defenses
// of ships stop.
func (w *World) interception(ships []*Ship) float64 {
	stop := 0.0
	for _, s := range ships {
		stop += s.Stats.Intercept * w.ShipOutput(s)
	}
	return stop
}

// jamming returns the share of enemy shots and missiles that the ECM suites of
// ships make miss. Each suite takes its share of what the others let through.
func (w *World) jamming(ships []*Ship) float64 {
	through := 1.0
	for _, s := range ships {
		through *= 1 - s.Stats.Jamming*w.ShipOutput(s)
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
		w.event(EventWarNews, c.ID, false, "%s: mines destroyed a %s", c.Name, f.Name)
	} else {
		w.event(EventWarNews, c.ID, false, "%s: mines dealt %.0f damage to a %s", c.Name, dealt, f.Name)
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
	if s.Stats.Attack == 0 {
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
	people, machines, victims := c.Population() > 0, c.Machines > 0, c.Owner
	w.strike(c, fire, "our ships")
	if machines {
		return true // nobody minds
	}
	if people {
		w.bombedPeople()
	}

	for i := range w.Polities {
		p := &w.Polities[i]
		switch {
		case p.ID == victims:
			p.Relation = max(-100, p.Relation-bombardRelation)
		case p.Contact == Contacted:
			p.Relation = max(-100, p.Relation-bombardOthers)
		}
	}
	return true
}

// bombardFire returns the firepower of the player's ships ordered to
// bombard at c.
func (w *World) bombardFire(c *Colony) float64 {
	fire := 0.0
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Bombard && s.Trip == nil && s.Body == c.Body && w.CanBombard(s) == nil {
			fire += w.ShipFirepower(s) * w.ShipOutput(s)
		}
	}
	if w.Research.Known[TechKineticBombardment] {
		fire *= bombardKinetic
	}
	return fire
}

// strike runs a day of bombardment from orbit with fire points of firepower on
// colony c. It ruins a share of the world, which is much bigger than a ship:
// facilities, defenses above all, soldiers, and people who happen to be there.
// Habitats lose living space, too, until nothing is left of them (human).
func (w *World) strike(c *Colony, fire float64, who string) {
	if fire == 0 {
		return
	}
	if w.Time-c.Bombarded > Day || c.Bombarded == 0 {
		kind := EventCombat
		if c.Owner != 0 {
			kind = EventWarNews // we do that
		}
		w.event(kind, c.ID, false, "%s is bombarded by %s", c.Name, who)
	}
	c.Bombarded = w.Time
	c.battle()
	share := 0.0
	if c.Type == Surface {
		share = fire / (bombardWorld * w.Bodies[c.Body].area())
	} else {
		share = fire / (bombardHabitat * math.Sqrt(Habitats[c.Type].People/habitatPeople))
	}
	share = min(1, share)
	soldiers, people := share*w.garrison(c), bombardPeople*share*float64(c.Population())
	if c.Type == Surface {
		soldiers, people = max(soldiers, bombardSoldiers*fire), max(people, bombardCivilians*fire)
	} else {
		c.Damage += share
	}
	w.loseGarrison(c, soldiers)
	c.kill(int64(math.Ceil(people)))
	c.Infrastructure *= 1 - share
	r := w.rand()
	for i, has := range c.Facilities {
		t, chance := FacilityType(i), share
		if t == Fortifications || t == DefenseLaser {
			chance *= bombardDefenses
		}
		if has && w.breakable(t) && r.Float64() < chance {
			c.Facilities[t] = false
			w.event(EventWarNews, c.ID, false, "%s: bombardment destroyed the %s", c.Name, Facilities[t].Name)
		}
	}
	if c.Type == Surface {
		return
	}
	if c.Damage >= 1 {
		w.event(EventWarNews, c.ID, false, "Bombardment destroyed %s", c.Name)
		w.remove(c)
		return
	}
	c.kill(c.Population() - int64(c.maxPeople(w)))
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
