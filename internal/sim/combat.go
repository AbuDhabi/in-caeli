package sim

import (
	"math"
	"slices"
)

// Combat rules. See docs/design/ships.md#conflict.
const (
	combatRate     = 1.0  // damage points per firepower point per hour
	garrisonPeople = 1e-3 // garrison soldiers per person
	garrisonFort   = 2    // garrison multiplier with fortifications
	groundRate     = 0.1  // soldiers lost per enemy soldier per day
	garrisonRegain = 0.1  // share of the garrison regained per quiet day
)

// atWar reports whether fleet f's polity is at war with the player.
func (w *World) atWar(f *Fleet) bool { return w.polity(f.Polity).War }

// hostileAt reports whether a fleet at war with the player is at body b.
func (w *World) hostileAt(b BodyID) bool {
	for i := range w.Fleets {
		if f := &w.Fleets[i]; f.Body == b && w.atWar(f) {
			return true
		}
	}
	return false
}

// armedAt reports whether an armed player ship that can fight is in orbit of b.
func (w *World) armedAt(b BodyID) bool {
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Trip == nil && s.Body == b && s.Stats.Attack > 0 && s.Flown() {
			return true
		}
	}
	return false
}

// lasersAt returns the player's colonies at b whose defense lasers still
// fire.
func (w *World) lasersAt(b BodyID) []*Colony {
	return slices.DeleteFunc(w.OwnColonies(b), func(c *Colony) bool {
		if c.Owner != 0 {
			return true
		}
		_, left := w.LaserHP(c)
		return left <= 0 || w.UnderWay(c)
	})
}

// enemyAt returns the colony at b that the player's troops and bombardment
// go for: the most populous one of a polity at war with us, or nil.
func (w *World) enemyAt(b BodyID) *Colony {
	return w.biggest(b, func(c *Colony) bool { return c.Owner != 0 && w.polity(c.Owner).War })
}

// combatStep runs every tick: fleets arrive, and at every body where
// fleets at war meet the player's ships or defenses, both
// sides fire for one hour (Lanchester: each side's damage is its
// firepower, so numbers count twice: more guns, and more hit points).
func (w *World) combatStep() {
	for i := range w.Fleets {
		f := &w.Fleets[i]
		if f.Target != NoBody && w.Time >= f.Arrive {
			f.Body, f.Target = f.Target, NoBody
			w.event(EventCombat, -1, false, "A %s arrived at %s", f.Name, w.Bodies[f.Body].Name)
			w.mineFleet(f)
		}
	}
	var bodies []BodyID
	for i := range w.Fleets {
		if f := &w.Fleets[i]; f.Body != NoBody && w.atWar(f) && !slices.Contains(bodies, f.Body) {
			bodies = append(bodies, f.Body)
		}
	}
	for _, b := range bodies {
		w.battle(b)
	}
	w.Fleets = slices.DeleteFunc(w.Fleets, func(f Fleet) bool { return f.HP <= 0 })
	w.Ships = slices.DeleteFunc(w.Ships, func(s Ship) bool { return s.Trip == nil && s.Stats.HP > 0 && s.HP <= 0 })
}

// battle fires one hour of combat at body b.
func (w *World) battle(b BodyID) {
	var ships []*Ship
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Trip == nil && s.Body == b && s.HP > 0 {
			ships = append(ships, s)
		}
	}
	lasers := w.lasersAt(b)
	if len(ships) == 0 && len(lasers) == 0 {
		return
	}
	var fleets []*Fleet
	alien := 0.0
	for i := range w.Fleets {
		if f := &w.Fleets[i]; f.Body == b && w.atWar(f) && f.HP > 0 {
			fleets = append(fleets, f)
			alien += f.Attack * alienFactor(w.polity(f.Polity)) * combatRate
		}
	}
	ours := 0.0
	for _, c := range lasers {
		ours += w.laserFire(c)
	}
	for _, s := range ships {
		ours += s.Stats.Attack * w.ShipOutput(s) * w.navyFactor()
	}
	ours *= w.PlayerFactor() * combatRate
	if w.Codebreaking() {
		ours *= codebreakerFactor
	}

	// Their fire: the colonies' defense lasers shield the ships.
	dealt := 0.0
	d := (alien - w.intercepted(ships, alien)) * (1 - w.jamming(ships))
	for _, c := range lasers {
		full, left := w.LaserHP(c)
		take := min(d, left)
		d -= take
		dealt += take
		c.LaserDamage = full - left + take
		if take == left {
			w.event(EventCombat, c.ID, false, "%s: the defense laser was silenced", c.Name)
		}
	}
	for _, s := range ships {
		if d <= 0 {
			break
		}
		take := min(d, s.HP)
		w.hit(s, take)
		d -= take
		dealt += take
		if s.HP <= 0 {
			w.event(EventCombat, -1, false, "%s was destroyed at %s", s.Name, w.Bodies[b].Name)
		}
	}
	for _, f := range fleets {
		w.polity(f.Polity).Inflicted += dealt * f.Attack * alienFactor(w.polity(f.Polity)) * combatRate / alien
	}

	// Our fire.
	for _, f := range fleets {
		if ours <= 0 {
			break
		}
		take := min(ours, f.HP)
		f.HP -= take
		ours -= take
		w.polity(f.Polity).Lost += take
		if f.HP <= 0 {
			w.event(EventCombat, -1, false, "We destroyed a %s at %s", f.Name, w.Bodies[b].Name)
		}
	}
}

// garrison returns the soldiers defending colony c.
func (w *World) garrison(c *Colony) float64 { return max(0, w.fullGarrison(c)-c.GarrisonLoss) }

// fullGarrison returns the garrison of colony c without losses.
func (w *World) fullGarrison(c *Colony) float64 {
	g := garrisonPeople * float64(c.Population()) * w.moraleFactor(c)
	if c.Has(Fortifications) {
		g *= garrisonFort
	}
	return g + c.Machines
}

// Garrison returns the strength of the forces that hold colony c, before
// technology.
func (w *World) Garrison(c *Colony) float64 { return w.garrison(c) }

// defenderFactor is the technology factor of colony c's owner.
func (w *World) defenderFactor(c *Colony) float64 {
	if c.Owner == 0 {
		return w.PlayerFactor()
	}
	if p := w.polity(c.Owner); p.Level >= 4 {
		return alienFactor(p)
	}
	return 1
}

// groundStep runs daily: it marks blockaded colonies, bombards enemy
// colonies, lands troops on those without defending ships or a firing defense laser, and
// lets quiet garrisons recover.
func (w *World) groundStep() {
	fought := map[ColonyID]bool{}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		was := c.Blockaded
		c.Blockaded = c.Owner == 0 && !w.UnderWay(c) && w.hostileAt(c.Body)
		if c.Blockaded && !was {
			w.event(EventCombat, c.ID, false, "%s is blockaded", c.Name)
		}
	}
	// Alien invasions of player colonies.
	for i := range w.Fleets {
		f := &w.Fleets[i]
		if f.Troops <= 0 || f.Body == NoBody || !w.atWar(f) {
			continue
		}
		c := w.ownAt(f.Body, nil) // the most populous first
		if c == nil || len(w.lasersAt(f.Body)) > 0 || w.armedAt(f.Body) {
			continue
		}
		if !fought[c.ID] { // once a day, however many fleets land
			c.battle()
		}
		fought[c.ID] = true
		if w.invade(c, &f.Troops, alienFactor(w.polity(f.Polity))) {
			w.capture(c, f.Polity)
		}
	}
	for i := range w.Colonies {
		if c := &w.Colonies[i]; w.uprisingStep(c) || w.bombard(c) {
			fought[c.ID] = true
		}
	}
	// Player invasions of enemy colonies.
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Troops <= 0 || s.Trip != nil {
			continue
		}
		c := w.enemyAt(s.Body)
		if c == nil || w.hostileAt(c.Body) {
			continue
		}
		fought[c.ID] = true
		if w.invade(c, &s.Troops, w.troopFactor()) {
			w.capture(c, 0)
		}
	}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if !fought[c.ID] {
			c.GarrisonLoss = max(0, c.GarrisonLoss-garrisonRegain*w.fullGarrison(c))
		}
		if full, _ := w.LaserHP(c); !w.hostileAt(c.Body) {
			c.LaserDamage = min(max(0, c.LaserDamage-laserRegain*full), full)
		}
	}
}

// invade fights one day of ground combat at colony c against troops with
// technology factor f, and reports whether the garrison fell. Fallen
// defenders are taken from the colony's people.
func (w *World) invade(c *Colony, troops *float64, f float64) bool {
	g := w.garrison(c)
	lossG := min(g, groundRate*(*troops)*f)
	*troops = max(0, *troops-groundRate*g*w.defenderFactor(c))
	c.GarrisonLoss += lossG
	c.takePeople(int64(math.Round(lossG)))
	return g-lossG <= 0
}

// capture gives colony c to polity owner (0 is the player).
func (w *World) capture(c *Colony, owner PolityID) {
	loser, ruling := w.polity(c.Owner), w.Ruling()
	c.Owner, c.GarrisonLoss, c.Blockaded, c.TowedBy = owner, 0, false, 0
	c.Queue, c.Proposals = nil, nil
	c.Uprising, c.Machines = nil, 0
	if loser != nil && loser.Level < 4 && w.regroup(loser) == nil && loser.War {
		w.endWar(loser) // that was their last world
	}
	if owner == 0 {
		if c.Population() > 0 {
			c.Faction, c.GrudgeUntil = ruling, w.Time+grudgeTime
		}
		c.Loyalty = w.LoyaltyTarget(c)
		w.event(EventCombat, c.ID, false, "Our troops took %s from the %s", c.Name, loser.Name)
		return
	}
	p := w.polity(owner)
	c.Construction = Automatic
	if sys := w.SystemOf(c.Body); !slices.Contains(p.Systems, sys) {
		p.Systems = append(p.Systems, sys)
	}
	w.event(EventCombat, c.ID, false, "The %s captured %s", p.Name, c.Name)
}
