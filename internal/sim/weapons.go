package sim

import (
	"math"
	"slices"
)

// Weapons, their range, and what makes them hit or miss. See
// docs/design/ships.md#battles.
const (
	closing  = 1e8 // m that the distance in a battle shrinks per hour
	shotHits = 0.9 // chance of a projectile or beam to hit at no distance
	shotFar  = 0.5 // share of that chance left at the edge of its range

	missileSalvos = 20   // hours a missile module can fire before it is empty
	missileBoost  = 10   // acceleration of a missile over that of its drive with nothing on it
	missileSpeed  = 2    // its top speed over the exhaust velocity of its drive
	missileFlight = 3600 // s of flight that halve the chance of a missile to hit
)

// Battle is a fight at a body. It is over when one side is gone.
type Battle struct {
	Body     BodyID
	Distance float64 // m between the two sides; it shrinks every hour
}

// missile is how the missiles of one side fly.
type missile struct {
	accel float64 // m/s²
	speed float64 // m/s at most
}

// missileOf returns the missile with sublight drive t, whose thrust and
// exhaust velocity technologies multiply by thrust and exhaust. It carries no
// people or delicate equipment, so it does much more than a ship (human).
func missileOf(t ComponentType, thrust, exhaust float64) missile {
	c := &ShipComponents[t]
	return missile{missileBoost * c.Thrust * thrust / c.Mass, missileSpeed * c.ExhaustVelocity * exhaust}
}

// missile returns how the player's missiles fly: with the best sublight drive
// known (human).
func (w *World) missile() missile {
	m := w.Modifier(ModDrive)
	return missileOf(w.best(CompThermalRocket), m, m*w.Modifier(ModExhaust))
}

// alienClass returns the design of the warships of polity p. Aliens build by the
// same rules and from analogs of our modules (human); their technology shows in
// which ones.
func alienClass(p *Polity) ShipClass {
	cl := ShipClass{Name: p.Species.Name + " frigate", Parts: []Part{{CompHull, 2}, {CompThermalRocket, 2}, {CompTank, 3}, {CompInterceptors, 2},
		{CompCoilgun, 2}, {CompArmor, 1}, {CompWhipple, 1}, {CompQuarters, 1}, {CompSupplies, 4}, {CompReactor, 2}}}
	switch {
	case p.Level >= 7 && p.TechLead >= 100:
		cl = ShipClass{Name: p.Species.Name + " battleship", Parts: []Part{{CompHull, 5}, {CompPulsedFusionDrive, 1}, {CompTank, 1},
			{CompShapedWarpDrive, 1}, {CompWarpTank, 2}, {CompRelay, 1}, {CompParticleBeam, 2}, {CompXRayLaser, 1},
			{CompBoronNitrideArmor, 3}, {CompMagneticShield, 1}, {CompECM, 1}, {CompQuarters, 2}, {CompSupplies, 6}, {CompReactor, 13}}}
	case p.Level >= 7:
		cl = ShipClass{Name: p.Species.Name + " cruiser", Parts: []Part{{CompHull, 4}, {CompFusionDrive, 2}, {CompTank, 1},
			{CompWarpDrive, 1}, {CompWarpTank, 2}, {CompRelay, 1}, {CompLaser, 3}, {CompShapedCharge, 1},
			{CompArmor, 3}, {CompPointDefense, 1}, {CompECM, 1}, {CompQuarters, 2}, {CompSupplies, 6}, {CompReactor, 5}}}
	}
	return cl
}

// drive returns the sublight drive of class c, which its missiles use, too.
func (c *ShipClass) drive() ComponentType {
	i := slices.IndexFunc(c.Parts, func(p Part) bool { return ShipComponents[p.Component].IsDrive() })
	return c.Parts[i].Component
}

// hits returns the chance of a missile to hit from distance d (m) if nothing
// stops it: the shorter its flight, the less its target can do.
func (m missile) hits(d float64) float64 {
	t := math.Sqrt(2 * d / m.accel)
	if burn := m.speed / m.accel; t > burn {
		t = burn + (d-m.speed*burn/2)/m.speed
	}
	return 1 / (1 + t/missileFlight)
}

// shotHit returns the chance of a projectile or beam with range r to hit from
// distance d (both m) if nothing jams it.
func shotHit(d, r float64) float64 { return shotHits * (1 - (1-shotFar)*d/r) }

// gun is a number of like weapons that fire this hour.
type gun struct {
	n       int
	power   float64 // damage points each does if it hits
	hit     float64 // chance to hit before jamming and interception
	missile bool
}

// shoot rolls the fire of guns against a side that makes the share jam of them
// miss and intercepts stop damage points of missiles, and returns the damage
// it takes.
func (w *World) shoot(guns []gun, jam, stop float64) float64 {
	missiles := 0.0
	for _, g := range guns {
		if g.missile {
			missiles += float64(g.n) * g.power
		}
	}
	through := 1.0
	if missiles > 0 {
		through -= min(interceptMax, stop/missiles)
	}
	r, damage := w.rand(), 0.0
	for _, g := range guns {
		hit := g.hit * (1 - jam)
		if g.missile {
			hit *= through
		}
		for range g.n {
			if r.Float64() < hit {
				damage += g.power
			}
		}
	}
	return damage
}

// weapon returns the module of index i in ClassStats.Weapons.
func weapon(i int) *Component { return &ShipComponents[int(CompInterceptors)+i] }

// ready reports whether s has weapons of index i that are not out of missiles.
func (s *Ship) ready(i int) bool {
	c := weapon(i)
	return s.Stats.Weapons[i] > 0 && (c.Salvos == 0 || s.Fired[i] < c.Salvos)
}

// CanFire reports whether s has a weapon that is not out of missiles.
func (s *Ship) CanFire() bool {
	for i := range s.Stats.Weapons {
		if s.ready(i) {
			return true
		}
	}
	return false
}

// Missiles returns how many missiles s has left and how many it can carry.
func (s *Ship) Missiles() (left, full int) {
	for i, n := range s.Stats.Weapons {
		salvos := weapon(i).Salvos
		left += n * max(0, salvos-s.Fired[i])
		full += n * salvos
	}
	return left, full
}

// Reach returns the longest range of the weapons, m; 0 without any.
func (s *ClassStats) Reach() float64 {
	r := 0.0
	for i, n := range s.Weapons {
		if n > 0 {
			r = max(r, weapon(i).Range)
		}
	}
	return r
}

// fireShip returns the guns of ship s that reach distance d. Their damage is
// multiplied by factor. Missiles are used up.
func (w *World) fireShip(s *Ship, d, factor float64) []gun {
	var guns []gun
	out := w.ShipOutput(s)
	if out == 0 {
		return nil
	}
	for i, n := range s.Stats.Weapons {
		c := weapon(i)
		if !s.ready(i) || d > c.Range {
			continue
		}
		g := gun{n: n, power: c.Attack * out * factor, missile: c.Salvos > 0}
		if g.missile {
			s.Fired[i]++
			g.hit = w.missile().hits(d)
		} else {
			g.hit = shotHit(d, c.Range)
		}
		guns = append(guns, g)
	}
	return guns
}

// fireFleet returns the guns of alien fleet f that reach distance d. Missiles
// are used up.
func (w *World) fireFleet(f *Fleet, d float64) []gun {
	p := w.polity(f.Polity)
	cl := alienClass(p)
	fly := missileOf(cl.drive(), 1, 1)
	var guns []gun
	fired := false
	for i, n := range f.Stats.Weapons {
		c := weapon(i)
		if !f.ready(i) || d > c.Range {
			continue
		}
		g := gun{n: n * f.Ships(), power: c.Attack * alienFactor(p), missile: c.Salvos > 0}
		if g.missile {
			fired, g.hit = true, fly.hits(d)
		} else {
			g.hit = shotHit(d, c.Range)
		}
		guns = append(guns, g)
	}
	if fired {
		f.Fired++
	}
	return guns
}

// fleetDefenses returns the share of our shots that fleets make miss, and how
// many damage points of missiles an hour they stop.
func (w *World) fleetDefenses(fleets []*Fleet) (jam, stop float64) {
	through := 1.0
	for _, f := range fleets {
		for range f.Ships() {
			through *= 1 - f.Stats.Jamming
			stop += f.Stats.Intercept
		}
	}
	return min(1-through, jammingMax), stop
}

// openingDistance returns the distance at which a battle opens: the longest
// range of any weapon there that can fire.
func (w *World) openingDistance(ships []*Ship, lasers []*Colony, fleets []*Fleet) float64 {
	d := 0.0
	for _, s := range ships {
		for i := range s.Stats.Weapons {
			if s.ready(i) && w.ShipOutput(s) > 0 {
				d = max(d, weapon(i).Range)
			}
		}
	}
	if len(lasers) > 0 {
		d = max(d, laserRange)
	}
	for _, f := range fleets {
		for i := range f.Stats.Weapons {
			if f.ready(i) {
				d = max(d, weapon(i).Range)
			}
		}
	}
	return d
}

// BattleAt returns the battle at body b, or nil.
func (w *World) BattleAt(b BodyID) *Battle {
	i := slices.IndexFunc(w.Battles, func(x Battle) bool { return x.Body == b })
	if i < 0 {
		return nil
	}
	return &w.Battles[i]
}

// restockMissiles sends s, which has nothing to do, to the nearest munitions
// factory of ours in its system once half of its missiles are gone, for
// automation a.
func (w *World) restockMissiles(s *Ship, a *ShipAutomation) bool {
	left, full := s.Missiles()
	if full == 0 || 2*left > full {
		return false
	}
	at, near, best := w.bodyPlace(s.Body, w.Time), NoBody, math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || !c.rearms() || w.SystemOf(c.Body) != at.System {
			continue
		}
		if d := distance(at, w.bodyPlace(c.Body, w.Time)); d < best {
			near, best = c.Body, d
		}
	}
	if near == NoBody || near == s.Body {
		return false
	}
	w.send(s, near, a, "to restock missiles at")
	return true
}

// arm gives the ships of a save from before weapons had a range the modules of
// their class.
func (w *World) arm() {
	for i := range w.Fleets {
		if f := &w.Fleets[i]; f.Stats.HP == 0 { // and fleets from before they had ships a design
			cl := alienClass(w.polity(f.Polity))
			f.Stats = cl.Stats()
		}
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Stats.Attack == 0 || s.Stats.Weapons != ([numWeapons]int{}) {
			continue
		}
		if j := w.ClassIndex(s.Class); j >= 0 {
			s.Stats.Weapons = w.Classes[j].Stats().Weapons
		}
	}
}

// Boarding (human): marines take a crippled ship once a battle has closed in.
const (
	crippled   = 0.25 // share of its hit points at or below which a ship can be boarded
	fleetCrew  = 100  // people who defend an alien warship beside its marines
	fleetGuard = 1000 // marines aboard the warship that is boarded, at most
)

// board has the marines of ships, which are ours, take the last warship of
// fleet f. They try only if they are the stronger. It returns the prize, which
// joins our navy (human), or nil.
func (w *World) board(ships []*Ship, f *Fleet) *Ship {
	ours, theirs := w.boarders(ships), w.fleetGuard(f)
	if f.HP > crippled*f.Stats.HP || ours <= theirs {
		return nil
	}
	lost := 1 - math.Sqrt(1-theirs*theirs/(ours*ours)) // Lanchester's square law
	p := w.polity(f.Polity)
	cl, st := alienClass(p), f.Stats
	prize := &Ship{Name: "Captured " + p.Species.Name + " warship", Class: cl.Name, Stats: st, Body: f.Body, HP: crippled * st.HP,
		Supplies: st.Supplies / 2, Propellant: st.Propellant / 2}
	for i := range prize.Fired {
		prize.Fired[i] = weapon(i).Salvos
	}
	for _, s := range ships {
		s.Marines = fallen(s.Marines, lost)
		n := min(st.Crew-prize.Crew, int(s.Marines))
		prize.Crew += n
		s.Marines -= float64(n)
	}
	p.Lost += f.HP
	f.HP = 0
	w.learnOf(p, infoCapture)
	w.event(EventCombat, -1, false, "Our marines captured a warship of the %s at %s", p.Name, w.Bodies[f.Body].Name)
	return prize
}

// boarders returns the strength of the marines aboard ships in a boarding.
func (w *World) boarders(ships []*Ship) float64 {
	n := 0.0
	for _, s := range ships {
		if s.HP > 0 {
			n += s.Marines
		}
	}
	return n * marineSpace * w.troopFactor()
}

// fleetGuard returns the strength that defends the last warship of f.
func (w *World) fleetGuard(f *Fleet) float64 {
	return (fleetCrew + min(f.Marines, fleetGuard)*marineSpace) * alienFactor(w.polity(f.Polity))
}

// boarded has the marines of fleet f take our ship s if it is crippled and
// they are the stronger, and reports whether it is lost.
func (w *World) boarded(s *Ship, f *Fleet) bool {
	p := w.polity(f.Polity)
	n := min(f.Marines, fleetGuard)
	theirs := n * marineSpace * alienFactor(p)
	ours := (float64(s.Crew) + s.Marines*marineSpace + s.Army*armyStrength) * w.PlayerFactor()
	if s.HP <= 0 || s.HP > crippled*s.Stats.HP || theirs <= ours {
		return false
	}
	f.Marines -= n * (1 - math.Sqrt(1-ours*ours/(theirs*theirs)))
	p.Inflicted += s.HP
	s.HP = 0
	w.event(EventCombat, -1, false, "Marines of the %s boarded and took %s at %s", p.Name, s.Name, w.Bodies[f.Body].Name)
	return true
}
