package sim

import (
	"math"
	"slices"
)

// Combat rules. See docs/design/ships.md#conflict.
const (
	combatRate     = 1.0  // damage points per firepower point per hour
	defenseAttack  = 50   // firepower points per defense installation
	defenseHP      = 500  // damage that destroys one defense installation
	garrisonPerDef = 2000 // soldiers per defense installation
	militiaShare   = 1e-3 // share of a colony's people who fight as militia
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

// armedAt reports whether an armed player ship is in orbit of b.
func (w *World) armedAt(b BodyID) bool {
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Trip == nil && s.Body == b && s.Stats.Attack > 0 {
			return true
		}
	}
	return false
}

// playerDefenses returns a player colony on b and how many facilities that
// fight fleets it has.
func (w *World) playerDefenses(b BodyID) (*Colony, int) {
	if c := w.ColonyAt(b); c != nil && c.Owner == 0 {
		n := 0
		for _, e := range emplacements {
			n += c.Count(e.Type, 0)
		}
		return c, n
	}
	return nil, 0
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
	c, defs := w.playerDefenses(b)
	if len(ships) == 0 && defs == 0 {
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
	if c != nil {
		ours = w.emplacementAttack(c)
	}
	for _, s := range ships {
		ours += s.Stats.Attack * w.ShipPower(s) * w.navyFactor()
	}
	ours *= w.PlayerFactor() * combatRate
	if w.Codebreaking() {
		ours *= codebreakerFactor
	}

	// Their fire: the colony's defenses shield the ships.
	dealt := 0.0
	d := alien * (1 - w.jamming(ships))
	for _, e := range emplacements {
		for c != nil && d > 0 && c.Count(e.Type, 0) > 0 {
			damage := c.emplacementDamage(e.Type)
			take := min(d, e.HP-*damage)
			*damage += take
			d -= take
			dealt += take
			if *damage >= e.HP {
				*damage = 0
				c.addFacilities(e.Type, 0, -1)
				w.event(EventCombat, c.ID, false, "%s: %s was destroyed", c.Name, e.Name)
			}
		}
	}
	for _, s := range ships {
		if d <= 0 {
			break
		}
		take := min(d, s.HP)
		s.HP -= take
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
func garrison(c *Colony) float64 { return max(0, fullGarrison(c)-c.GarrisonLoss) }

// fullGarrison returns the garrison of colony c without losses.
func fullGarrison(c *Colony) float64 {
	g := garrisonPerDef*float64(c.Count(Defense, 0)) + militiaShare*float64(c.Population())
	if c.Machines {
		g += machineGarrison * float64(c.facilities())
	}
	return g
}

// Garrison returns the strength of the forces that hold colony c, before
// technology.
func (c *Colony) Garrison() float64 { return garrison(c) }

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
// colonies, lands troops on those without defending ships or defenses, and
// lets quiet garrisons recover.
func (w *World) groundStep() {
	fought := map[ColonyID]bool{}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		was := c.Blockaded
		c.Blockaded = c.Owner == 0 && w.hostileAt(c.Body)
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
		c, defs := w.playerDefenses(f.Body)
		if c == nil || defs > 0 || w.armedAt(f.Body) {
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
		c := w.ColonyAt(s.Body)
		if c == nil || c.Owner == 0 || !w.polity(c.Owner).War || w.hostileAt(c.Body) {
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
			c.GarrisonLoss = max(0, c.GarrisonLoss-garrisonRegain*fullGarrison(c))
		}
	}
}

// invade fights one day of ground combat at colony c against troops with
// technology factor f, and reports whether the garrison fell. Fallen
// defenders are taken from the colony's people.
func (w *World) invade(c *Colony, troops *float64, f float64) bool {
	g := garrison(c)
	lossG := min(g, groundRate*(*troops)*f)
	*troops = max(0, *troops-groundRate*g*w.defenderFactor(c))
	c.GarrisonLoss += lossG
	c.takePeople(int64(math.Round(lossG)))
	return g-lossG <= 0
}

// capture gives colony c to polity owner (0 is the player).
func (w *World) capture(c *Colony, owner PolityID) {
	old := c.Owner
	c.Owner, c.GarrisonLoss, c.Blockaded = owner, 0, false
	c.Queue, c.ShipQueue, c.Proposals = nil, nil, nil
	c.Uprising, c.Machines = nil, false
	if owner == 0 {
		p := w.polity(old)
		w.event(EventCombat, c.ID, false, "Our troops took %s from the %s", c.Name, p.Name)
		if p.Level == MachineLevel {
			w.endWar(p) // they had one world
		}
		return
	}
	p := w.polity(owner)
	c.Construction.Mode = Automatic
	if sys := w.SystemOf(c.Body); !slices.Contains(p.Systems, sys) {
		p.Systems = append(p.Systems, sys)
	}
	w.event(EventCombat, c.ID, false, "The %s captured %s", p.Name, c.Name)
}
