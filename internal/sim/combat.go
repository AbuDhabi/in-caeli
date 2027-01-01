package sim

import (
	"cmp"
	"fmt"
	"slices"
)

// Combat rules. See docs/design/ships.md#conflict.
const (
	garrisonPeople = 1e-3 // of the people of a colony who are its militia (human)
	garrisonFort   = 2    // multiplier of the defenders' strength with fortifications (human)
	groundRate     = 0.1  // soldiers lost per enemy soldier per day
	garrisonRegain = 0.1  // share of the militia regained per quiet day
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
		if s := &w.Ships[i]; s.Trip == nil && s.Body == b && s.CanFire() && s.Flown() {
			return true
		}
	}
	return false
}

// lasersAt returns the player's colonies at b whose defense lasers still
// fire.
func (w *World) lasersAt(b BodyID) []*Colony {
	return slices.DeleteFunc(w.OwnColonies(b), func(c *Colony) bool { return c.Owner != 0 || !w.lasing(c) })
}

// lasing reports whether colony c has a defense laser that still fires.
func (w *World) lasing(c *Colony) bool {
	_, left := w.LaserHP(c)
	return left > 0 && !w.UnderWay(c)
}

// enemyLasersAt returns the colonies at b of polities at war with us whose
// defense lasers still fire.
func (w *World) enemyLasersAt(b BodyID) []*Colony {
	var cs []*Colony
	for c := range w.ColoniesAt(b) {
		if c.Owner != 0 && w.polity(c.Owner).War && w.lasing(c) {
			cs = append(cs, c)
		}
	}
	return cs
}

// enemyAt returns the colony at b that the player's troops go for: the most populous one of a polity at war with us, or nil.
func (w *World) enemyAt(b BodyID) *Colony {
	return w.biggest(b, func(c *Colony) bool { return c.Owner != 0 && w.polity(c.Owner).War })
}

// Foes returns the colonies on the surface of the same world as c, itself on the
// surface, that are at war with it, the most populous first. Habitats stay out
// of the fight (decision).
func (w *World) Foes(c *Colony) []*Colony {
	var foes []*Colony
	if c.Type != Surface || c.Owner == noOwner {
		return nil
	}
	for o := range w.ColoniesAt(c.Body) {
		if o.Type == Surface && (o.Owner == 0) != (c.Owner == 0) && w.polity(max(o.Owner, c.Owner)).War {
			foes = append(foes, o)
		}
	}
	slices.SortStableFunc(foes, func(a, b *Colony) int { return cmp.Compare(b.Population(), a.Population()) })
	return foes
}

// GroundStrength returns the strength of all who defend colony c, militia
// included, with technology.
func (w *World) GroundStrength(c *Colony) float64 { return w.garrison(c) * w.defenderFactor(c) }

// combatStep runs every tick: fleets arrive, and at every body where
// fleets at war meet the player's ships or defenses, or our ships meet the
// defense laser of an enemy colony, both sides fire for one hour with what reaches the other, and close in.
func (w *World) combatStep() {
	for i := range w.Fleets {
		f := &w.Fleets[i]
		if f.Target != NoBody && w.Time >= f.Arrive {
			f.Body, f.Target = f.Target, NoBody
			kind := EventCombat
			if !w.atWar(f) {
				kind = EventWarNews
			}
			w.event(kind, -1, false, "A %s arrived at %s", f.Name, w.Bodies[f.Body].Name)
			w.mineFleet(f)
		}
	}
	var bodies []BodyID
	for i := range w.Fleets {
		if f := &w.Fleets[i]; f.Body != NoBody && w.atWar(f) && !slices.Contains(bodies, f.Body) {
			bodies = append(bodies, f.Body)
		}
	}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner > 0 && c.Has(DefenseLaser) && w.polity(c.Owner).War && w.lasing(c) && !slices.Contains(bodies, c.Body) &&
			slices.ContainsFunc(w.Ships, func(s Ship) bool { return s.Trip == nil && s.Body == c.Body }) {
			bodies = append(bodies, c.Body)
		}
	}
	var battles []Battle
	var prizes []Ship
	for _, b := range bodies {
		battles, prizes = w.battle(b, battles, prizes)
	}
	w.Battles = battles
	w.Fleets = slices.DeleteFunc(w.Fleets, func(f Fleet) bool { return f.HP <= 0 })
	w.Ships = slices.DeleteFunc(w.Ships, func(s Ship) bool { return s.Trip == nil && s.Stats.HP > 0 && s.HP <= 0 })
	for _, s := range prizes {
		w.NextShip++
		s.ID = w.NextShip
		s.Name = fmt.Sprintf("%s %d", s.Name, s.ID)
		w.Ships = append(w.Ships, s)
	}
}

// battle fights one hour at body b. It adds the battle to battles and the
// warships our marines capture to prizes, and returns both.
func (w *World) battle(b BodyID, battles []Battle, prizes []Ship) ([]Battle, []Ship) {
	var ships []*Ship
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Trip == nil && s.Body == b && s.HP > 0 {
			ships = append(ships, s)
		}
	}
	lasers, enemies := w.lasersAt(b), w.enemyLasersAt(b)
	var fleets []*Fleet
	alien := 0.0
	share := map[PolityID]float64{} // of their firepower
	for _, c := range enemies {
		alien += w.laserFire(c) * w.defenderFactor(c)
		share[c.Owner] += w.laserFire(c) * w.defenderFactor(c)
	}
	for i := range w.Fleets {
		if f := &w.Fleets[i]; f.Body == b && w.atWar(f) && f.HP > 0 {
			fleets = append(fleets, f)
			alien += f.Attack() * alienFactor(w.polity(f.Polity))
			share[f.Polity] += f.Attack() * alienFactor(w.polity(f.Polity))
		}
	}
	if len(ships) == 0 && (len(lasers) == 0 || len(fleets) == 0) {
		return battles, prizes
	}
	now := Battle{Body: b}
	if was := w.BattleAt(b); was != nil {
		now.Distance = was.Distance
	} else {
		now.Distance = w.openingDistance(ships, append(slices.Clone(lasers), enemies...), fleets)
	}
	battles = append(battles, Battle{b, max(0, now.Distance-closing)})

	factor := w.PlayerFactor()
	if w.Codebreaking() {
		factor *= codebreakerFactor
	}
	var our, their []gun
	for _, c := range lasers {
		if now.Distance <= laserRange {
			our = append(our, gun{n: laserShots, power: w.laserFire(c) / laserShots * factor, hit: shotHit(now.Distance, laserRange)})
		}
	}
	for _, s := range ships {
		our = append(our, w.fireShip(s, now.Distance, factor*w.navyFactor())...)
	}
	for _, c := range enemies {
		if now.Distance <= laserRange {
			their = append(their, gun{n: laserShots, power: w.laserFire(c) / laserShots * w.defenderFactor(c), hit: shotHit(now.Distance, laserRange)})
		}
	}
	for _, f := range fleets {
		their = append(their, w.fireFleet(f, now.Distance)...)
	}
	jam, stop := w.fleetDefenses(fleets)
	ours := w.shoot(our, jam, stop)
	d := w.shoot(their, w.jamming(ships), w.interception(ships))

	// Their fire: the colonies' defense lasers shield the ships.
	dealt := 0.0
	for _, c := range lasers {
		take := w.hitLaser(c, d)
		d -= take
		dealt += take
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
			w.event(EventWarNews, -1, false, "%s was destroyed at %s", s.Name, w.Bodies[b].Name)
		}
	}
	if alien > 0 {
		for id, s := range share {
			w.polity(id).Inflicted += dealt * s / alien
		}
	}

	// Our fire: their lasers shield their fleets, too. It only cripples the last warship of a fleet if marines can take it.
	for _, c := range enemies {
		take := w.hitLaser(c, ours)
		ours -= take
		w.polity(c.Owner).Lost += take
	}
	for _, f := range fleets {
		if ours <= 0 {
			break
		}
		take := min(ours, f.HP)
		if now.Distance == 0 && w.boarders(ships) > w.fleetGuard(f) {
			take = min(take, max(0, f.HP-crippled*f.Stats.HP))
		}
		f.HP -= take
		ours -= take
		w.polity(f.Polity).Lost += take
		if f.HP <= 0 {
			w.event(EventWarNews, -1, false, "We destroyed a %s at %s", f.Name, w.Bodies[b].Name)
		}
	}
	if now.Distance > 0 {
		return battles, prizes
	}
	for _, f := range fleets {
		if f.HP <= 0 {
			continue
		}
		if prize := w.board(ships, f); prize != nil {
			prizes = append(prizes, *prize)
			continue
		}
		for _, s := range ships {
			w.boarded(s, f)
		}
	}
	return battles, prizes
}

// hitLaser deals up to d points of damage to colony c's defense laser and
// returns how many it took.
func (w *World) hitLaser(c *Colony, d float64) float64 {
	full, left := w.LaserHP(c)
	take := min(d, left)
	c.LaserDamage = full - left + take
	if take == left {
		w.event(EventWarNews, c.ID, false, "%s: the defense laser was silenced", c.Name)
	}
	return take
}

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

// groundStep runs daily: it trains soldiers, marks blockaded colonies, has both sides bombard
// enemy colonies from orbit, lands troops on those without defending ships or a firing defense laser,
// has colonies at war on one world fight, and lets quiet garrisons recover.
func (w *World) groundStep() {
	fought, met := map[ColonyID]bool{}, map[BodyID]bool{}
	// clash fights a day of ground combat at colony c against troops ts of polity
	// by, if any, and the colonies on its world that are at war with it. Those
	// without defenders left change hands.
	clash := func(c *Colony, ts []troops, f float64, by PolityID) {
		foes, owner := w.Foes(c), c.Owner
		if len(foes) > 0 {
			met[c.Body] = true
			for _, o := range append([]*Colony{c}, foes...) {
				o.GarrisonLoss = max(0, o.GarrisonLoss-recruitRate*w.fullMilitia(o))
				if !fought[o.ID] {
					o.battle()
				}
				fought[o.ID] = true
			}
		}
		fought[c.ID] = true
		if w.invade(c, ts, f) {
			w.capture(c, by)
			return
		}
		for _, o := range foes {
			if w.garrison(o) <= 0 && w.garrison(c) > 0 {
				w.capture(o, owner)
			}
		}
	}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		w.train(c)
		was := c.Blockaded
		c.Blockaded = c.Owner == 0 && !w.UnderWay(c) && w.hostileAt(c.Body)
		if c.Blockaded && !was {
			w.event(EventCombat, c.ID, false, "%s is blockaded", c.Name)
		}
		was, c.Fighting = c.Fighting, false
		if foes := w.Foes(c); c.Owner == 0 && len(foes) > 0 {
			c.Fighting = true
			if !was {
				w.event(EventCombat, c.ID, false, "Ground war on %s: %s and %s fight until one of them falls", w.Bodies[c.Body].Name, c.Name, foes[0].Name)
			}
		}
	}
	// Alien invasions of player colonies: the fleets of a polity land together.
	for i := range w.Polities {
		p := &w.Polities[i]
		if !p.War {
			continue
		}
		at, fire := map[BodyID][]troops{}, map[BodyID]float64{}
		skill := p.Species.prowess()
		var bodies []BodyID
		for j := range w.Fleets {
			if f := &w.Fleets[j]; f.Polity == p.ID && f.Body != NoBody {
				if at[f.Body] == nil {
					bodies = append(bodies, f.Body)
				}
				at[f.Body] = append(at[f.Body], troops{&f.Army, &f.Marines, skill, skill})
				fire[f.Body] += f.Attack() * alienFactor(p)
			}
		}
		for _, b := range bodies {
			c := w.ownAt(b, nil) // the most populous first
			if c == nil || w.armedAt(b) {
				continue
			}
			w.strike(c, fire[b], 0, "a "+p.Species.Name+" fleet")
			fought[c.ID] = true
			if c.Owner != 0 || len(w.lasersAt(b)) > 0 || strength(c, at[b]) == 0 {
				continue
			}
			clash(c, at[b], alienFactor(p), p.ID)
		}
	}
	for i := range w.Colonies {
		if c := &w.Colonies[i]; w.uprisingStep(c) || w.civilWarStep(c) || w.bombard(c) {
			fought[c.ID] = true
		}
	}
	// Player invasions of enemy colonies: all ships there land together.
	at := map[BodyID][]troops{}
	var bodies []BodyID
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Trip != nil || w.enemyAt(s.Body) == nil {
			s.Drop = false
		}
		if s.lands() && s.Trip == nil && (!s.HoldTroops || s.Drop) {
			if at[s.Body] == nil {
				bodies = append(bodies, s.Body)
			}
			at[s.Body] = append(at[s.Body], troops{&s.Army, &s.Marines, w.skill(s.force(UnitArmy)), w.skill(s.force(UnitMarines))}, troops{&s.RobotArmy, &s.RobotMarines, 1, 1})
		}
	}
	for _, b := range bodies {
		c, stop := w.DropSite(b)
		if c == nil || stop != "" || strength(c, at[b]) == 0 {
			continue
		}
		clash(c, at[b], w.troopFactor(), 0)
	}
	// Where nobody landed, the colonies fight alone.
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Fighting && !met[c.Body] {
			if foes := w.Foes(c); len(foes) > 0 {
				clash(foes[0], nil, 0, 0)
			}
		}
	}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if !fought[c.ID] {
			c.GarrisonLoss = max(0, c.GarrisonLoss-garrisonRegain*w.fullMilitia(c))
		}
		if c.Species != 0 && c.Owner != noOwner && c.Population() == 0 {
			if c.Settled && c.Owner == 0 {
				w.deserted(c)
			} else {
				w.extinct(c)
			}
		} else if c.Owner > 0 && !c.Outpost && c.Population() == 0 && w.garrison(c) == 0 {
			w.event(EventWarNews, c.ID, false, "Nobody is left at %s", c.Name)
			w.remove(c) // so that nobody rules an empty world
		}
		if full, _ := w.LaserHP(c); full > 0 && (c.Owner == 0 && !w.hostileAt(c.Body) || c.Owner != 0 && !w.armedAt(c.Body)) {
			c.LaserDamage = min(max(0, c.LaserDamage-laserRegain*full), full)
		}
	}
}

// troops are soldiers of a ship or alien fleet that lands, with what their
// species multiplies their strength by.
type troops struct {
	army, marines           *float64
	armySkill, marinesSkill float64
}

// strength returns the strength of landing troops ts at colony c, before
// technology.
func strength(c *Colony, ts []troops) float64 {
	sum := 0.0
	for _, t := range ts {
		sum += landing(c, *t.army*t.armySkill, *t.marines*t.marinesSkill)
	}
	return sum
}

// invade fights one day of ground combat at colony c against troops ts with
// technology factor f, and the garrisons of its foes on the same world, and
// reports whether its own garrison fell. Its hits fall on them by strength.
func (w *World) invade(c *Colony, ts []troops, f float64) bool {
	g, landed, foes := w.garrison(c), 0.0, w.Foes(c)
	attack := strength(c, ts) * f
	sum := attack
	for _, o := range foes {
		sum += w.GroundStrength(o)
	}
	if sum == 0 {
		return false
	}
	lossG, hits := min(g, groundRate*sum), groundRate*w.GroundStrength(c)
	for _, o := range foes {
		w.loseGarrison(o, hits*w.GroundStrength(o)/sum)
	}
	hits *= attack / sum
	for _, t := range ts {
		landed += *t.marines
		if c.Type.TakesArmies() {
			landed += *t.army
		}
	}
	share := hits / landed
	for _, t := range ts {
		*t.marines = fallen(*t.marines, share)
		if c.Type.TakesArmies() {
			*t.army = fallen(*t.army, share)
		}
	}
	w.loseGarrison(c, lossG)
	return g-lossG <= 0
}

// capture gives colony c to polity owner (0 is the player), unless its people
// cannot be ruled by us.
func (w *World) capture(c *Colony, owner PolityID) {
	loser, ruling := w.polity(c.Owner), w.Ruling()
	if owner == 0 && c.Species != 0 {
		if !c.Defiant {
			w.learnOf(w.polity(c.Species), conquestInsight)
		}
		if why := w.CanRule(c); why != nil {
			w.defy(c, why)
			return
		}
		w.subdue(c)
	}
	c.Owner, c.GarrisonLoss, c.Blockaded, c.TowedBy = owner, 0, false, 0
	c.standDown()
	c.Queue, c.Proposals = nil, nil
	c.Uprising, c.CivilWar, c.Machines = nil, nil, 0
	if loser != nil && w.regroup(loser) == nil && loser.War {
		w.endWar(loser) // that was their last world
	}
	if owner == 0 {
		if c.Population() > 0 {
			c.Faction, c.GrudgeUntil = ruling, w.Time+grudgeTime
		}
		c.Loyalty = w.LoyaltyTarget(c)
		w.event(EventWarNews, c.ID, false, "Our troops took %s from the %s", c.Name, loser.Name)
		return
	}
	p := w.polity(owner)
	c.Construction = Automatic
	if sys := w.SystemOf(c.Body); !slices.Contains(p.Systems, sys) {
		p.Systems = append(p.Systems, sys)
	}
	w.event(EventWarNews, c.ID, false, "The %s captured %s", p.Name, c.Name)
}
