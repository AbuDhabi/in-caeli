package sim

import (
	"fmt"
	"math"
	"slices"
)

// Militia, armies, marines and robot armies (human). See docs/design/ships.md#armed-forces.
const (
	ArmySize          = 1e6   // people in an army
	MarineSize        = 1e3   // people in a marine battalion
	robotArmyPoints   = 2.5e5 // industry points of a robot army, which is as large and strong as an army
	robotMarinePoints = 1e3   // and of a robot marine battalion
	maxSoldiers       = 0.1   // most of a colony's people it can have under arms

	armyTraining   = Year     // of raw recruits
	marineTraining = 2 * Year //
	reserveSpeed   = 6        // times faster that reservists train
	reserveLoss    = 0.1      // share of the reservists lost a year

	// Strength of a soldier; that of a militiaman is 1.
	armyStrength   = 5
	marineStrength = 5  // on a world
	marineSpace    = 10 // aboard ships and small habitats
)

// TakesArmies reports whether armies fit into and fight for a colony of type
// t: worlds, and the habitats that hold 10 million people or more.
func (t ColonyType) TakesArmies() bool {
	return t == Surface || t == ONeillCylinder || t == McKendreeCylinder
}

// landing returns the strength of an army, of people or robots, and marines
// (soldiers) that fight at colony c, before technology.
func landing(c *Colony, army, marines float64) float64 {
	if c.Type.TakesArmies() {
		return armyStrength*army + marineStrength*marines
	}
	return marineSpace * marines
}

// Soldiers returns the soldiers aboard s, robots included.
func (s *Ship) Soldiers() float64 { return s.troops() + s.RobotArmy + s.RobotMarines }

// troops returns the soldiers aboard s who are people.
func (s *Ship) troops() float64 { return s.Army + s.Marines }

// lands reports whether s carries soldiers who fight on the ground: not the
// marines who are the crew of a ship they captured.
func (s *Ship) lands() bool { return s.Stats.Troops > 0 && s.Soldiers() > 0 }

// loseSoldiers takes a share of the soldiers aboard s.
func (s *Ship) loseSoldiers(share float64) {
	for u := range numUnits {
		n := s.force(u).n
		*n = fallen(*n, share)
	}
}

// fallen returns what is left of n soldiers after a share fell: whole people.
func fallen(n, share float64) float64 { return math.Floor(n*(1-min(1, share)) + 1e-6) }

// fort multiplies the strength of the defenders of colony c with
// fortifications and their decadence.
func (w *World) fort(c *Colony) float64 {
	f := w.moraleFactor(c)
	if c.Has(Fortifications) {
		f *= garrisonFort
	}
	return f
}

// citizen returns the strength of one of the people of colony c in its militia.
func (w *World) citizen(c *Colony) float64 { return w.fort(c) * w.Prowess(c.Species) }

// fullMilitia returns the strength of the militia of colony c without losses,
// in a civil war that of the government,
// or of the machines that hold it.
func (w *World) fullMilitia(c *Colony) float64 {
	return garrisonPeople*(1-c.rebels())*float64(c.Population())*w.citizen(c) + c.Machines
}

// militia returns what is left of fullMilitia.
func (w *World) militia(c *Colony) float64 { return max(0, w.fullMilitia(c)-c.GarrisonLoss) }

// garrison returns the strength that defends colony c, before technology: its
// militia, and the armies, robots and marines stationed there.
func (w *World) garrison(c *Colony) float64 {
	return w.militia(c) + w.landed(c, c.force)*w.fort(c)
}

// Garrison returns the strength of the forces that hold colony c, before
// technology.
func (w *World) Garrison(c *Colony) float64 { return w.garrison(c) }

// Militia returns how many people of colony c fight in its militia now.
func (w *World) Militia(c *Colony) float64 { return (w.militia(c) - c.Machines) / w.citizen(c) }

// loseGarrison takes d points of strength from the defenders of colony c, each
// kind the same share. Fallen militia are taken from the colony's people.
func (w *World) loseGarrison(c *Colony, d float64) {
	g := w.garrison(c)
	if g <= 0 {
		return
	}
	share := min(1, d/g)
	militia := share * w.militia(c)
	c.GarrisonLoss += militia
	c.takePeople(int64(math.Ceil(militia - 1e-6))) // up, so that the last few of a people who fight on fall, too
	c.loseSoldiers(share)
}

// loseSoldiers takes a share of the soldiers stationed at c.
func (c *Colony) loseSoldiers(share float64) {
	for u := range numUnits {
		n := c.force(u).n
		*n = fallen(*n, share)
	}
}

// Unit is a kind of soldiers that is counted in whole units.
type Unit uint8

const (
	UnitMarines Unit = iota
	UnitArmy
	UnitRobotMarines
	UnitRobotArmy
	numUnits
)

func (u Unit) String() string {
	return [numUnits]string{"a marine battalion", "an army", "a robot marine battalion", "a robot army"}[u]
}

// Size returns the soldiers in a full unit.
func (u Unit) Size() float64 {
	if u.army() {
		return ArmySize
	}
	return MarineSize
}

func (u Unit) army() bool { return u == UnitArmy || u == UnitRobotArmy }

// unitOf returns the army, or marine battalion, that people mobilize as.
func unitOf(army bool) Unit {
	if army {
		return UnitArmy
	}
	return UnitMarines
}

// units returns the soldiers of the armies or the marines of colony c, and the
// size of one unit of them.
func (c *Colony) units(army bool) (n *float64, size float64) {
	u := unitOf(army)
	return c.force(u).n, u.Size()
}

// Origin is the share of some soldiers who were trained at a colony. In lists
// that go from one force to another, it is their number.
type Origin struct {
	Colony ColonyID
	Share  float64
}

// force is the armies, the marines or the robot armies at a colony or aboard a
// ship, with where they were trained or built: in a civil war, only those from
// there join the rebels (human).
type force struct {
	n    *float64  // soldiers
	from *[]Origin // the shares trained elsewhere than at home
	home ColonyID
}

func (c *Colony) force(u Unit) force {
	switch u {
	case UnitArmy:
		return force{&c.Army, &c.ArmyFrom, c.ID}
	case UnitRobotMarines:
		return force{&c.RobotMarines, &c.RobotMarinesFrom, c.ID}
	case UnitRobotArmy:
		return force{&c.RobotArmy, &c.RobotArmyFrom, c.ID}
	}
	return force{&c.Marines, &c.MarinesFrom, c.ID}
}

// force returns the soldiers aboard s. Those of saves from before their origin
// counted are from the home world.
func (s *Ship) force(u Unit) force {
	switch u {
	case UnitArmy:
		return force{&s.Army, &s.ArmyFrom, 0}
	case UnitRobotMarines:
		return force{&s.RobotMarines, &s.RobotMarinesFrom, 0}
	case UnitRobotArmy:
		return force{&s.RobotArmy, &s.RobotArmyFrom, 0}
	}
	return force{&s.Marines, &s.MarinesFrom, 0}
}

// people returns how many of f come from each colony, home first.
func (f force) people() []Origin {
	list := []Origin{{f.home, *f.n}}
	if *f.n == 0 {
		return list // the shares are those of soldiers who are gone
	}
	for _, o := range *f.from {
		n := min(math.Round(o.Share**f.n), list[0].Share)
		list[0].Share -= n
		list = append(list, Origin{o.Colony, n})
	}
	return list
}

// set makes f consist of list, with home first.
func (f force) set(list []Origin) {
	*f.n = 0
	for _, o := range list {
		*f.n += o.Share
	}
	*f.from = nil
	for _, o := range list[1:] {
		if o.Share > 0 {
			*f.from = append(*f.from, Origin{o.Colony, o.Share / *f.n})
		}
	}
}

// add puts the soldiers of list into f.
func (f force) add(list []Origin) {
	have := f.people()
	for _, o := range list {
		i := slices.IndexFunc(have, func(h Origin) bool { return h.Colony == o.Colony })
		if i < 0 {
			have = append(have, o)
			continue
		}
		have[i].Share += o.Share
	}
	f.set(have)
}

// take removes n soldiers from f and returns them, those trained at home first.
func (f force) take(n float64) []Origin {
	have := f.people()
	out := slices.Clone(have)
	for i := range have {
		out[i].Share = min(n, have[i].Share)
		have[i].Share -= out[i].Share
		n -= out[i].Share
	}
	f.set(have)
	return out
}

// Offworld returns the share of the soldiers in units u stationed at colony c
// that were trained or built elsewhere. They never join rebels.
func (c *Colony) Offworld(u Unit) float64 { return c.force(u).offworld() }

func (f force) offworld() float64 {
	if *f.n == 0 {
		return 0
	}
	return 1 - f.people()[0].Share / *f.n
}

// Training is the people of a colony who began to become soldiers on one day.
// All of them train at the same time, however many there are (human).
type Training struct {
	Army    bool // or marines
	Reserve bool // they were soldiers before
	People  float64
	Ordered Time
	Ready   Time
}

// trainingTime returns how long recruits, or reservists, train.
func trainingTime(army, reserve bool) Time {
	t := Time(marineTraining)
	if army {
		t = armyTraining
	}
	if reserve {
		t /= reserveSpeed
	}
	return t
}

// InTraining returns how many people of colony c are becoming soldiers of
// armies, or marines.
func (c *Colony) InTraining(army bool) float64 {
	n := 0.0
	for _, t := range c.Training {
		if t.Army == army {
			n += t.People
		}
	}
	return n
}

// reserve returns the reservists of armies or of marines at colony c.
func (c *Colony) reserve(army bool) *float64 {
	if army {
		return &c.ArmyReserve
	}
	return &c.MarineReserve
}

// Reservists returns how many citizens of colony c train quickly to become
// soldiers of armies, or marines, again.
func (c *Colony) Reservists(army bool) float64 {
	return math.Floor(min(*c.reserve(army), float64(c.Population())))
}

// train runs daily: training ends at colony c, and the reservists get fewer.
func (w *World) train(c *Colony) {
	for _, army := range []bool{true, false} {
		n := 0.0
		c.Training = slices.DeleteFunc(c.Training, func(t Training) bool {
			if t.Army != army || t.Ready > w.Time {
				return false
			}
			n += t.People
			return true
		})
		if n > 0 {
			c.force(unitOf(army)).add([]Origin{{c.ID, n}})
			name := "marines"
			if army {
				name = "soldiers"
			}
			w.event(EventConstructionDone, c.ID, false, "%s: %s %s finished their training", c.Name, formatPeople(int64(n)), name)
		}
		*c.reserve(army) *= 1 - reserveLoss/daysPerYear
	}
}

// standDown ends the armed forces of colony c when others take it: those in
// training go home.
func (c *Colony) standDown() {
	for _, t := range c.Training {
		c.comeHome(t.People)
	}
	c.Training = nil
	c.ArmyReserve, c.MarineReserve = 0, 0
	for u := range numUnits {
		c.force(u).set([]Origin{{c.ID, 0}})
	}
}

// comeHome makes n soldiers or trainees citizens of colony c.
func (c *Colony) comeHome(n float64) {
	natives := c.Natives
	c.addPeople(int64(n))
	c.Natives = natives // they were counted before they left
}

// Mobilize trains people of a colony as an army or a marine battalion (human),
// reservists first. It brings a unit with losses back to full strength before
// it makes a new one.
type Mobilize struct {
	Colony ColonyID
	Army   bool
}

func (c Mobilize) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	have, size := col.units(c.Army)
	training := col.InTraining(c.Army)
	n := size - math.Mod(*have+training, size)
	soldiers := col.Army + col.Marines + training + col.InTraining(!c.Army)
	switch {
	case c.Army && !col.Type.TakesArmies():
		return fmt.Errorf("%s has no room for an army", col.Name)
	case soldiers+n > maxSoldiers*(float64(col.Population())+soldiers):
		return fmt.Errorf("%s has too few people for %s: at most a tenth of them can be soldiers", col.Name, unitOf(c.Army))
	}
	old := min(n, col.Reservists(c.Army))
	*col.reserve(c.Army) -= old
	col.takePeople(int64(n))
	for _, t := range []Training{{Reserve: true, People: old}, {People: n - old}} {
		t.Army, t.Ordered, t.Ready = c.Army, w.Time, w.Time+trainingTime(c.Army, t.Reserve)
		col.enlist(t)
	}
	return nil
}

// enlist adds t to those in training at colony c, together with others of its
// kind ordered on the same day.
func (c *Colony) enlist(t Training) {
	if t.People == 0 {
		return
	}
	for i := range c.Training {
		if o := &c.Training[i]; o.Army == t.Army && o.Reserve == t.Reserve && o.Ordered/Day == t.Ordered/Day {
			o.People += t.People
			return
		}
	}
	c.Training = append(c.Training, t)
}

// Demobilize sends an army or a marine battalion of a colony home at once
// (human): those in training first, the last to be ready before the others,
// then those of a unit with losses. Soldiers become reservists.
type Demobilize struct {
	Colony ColonyID
	Army   bool
}

func (c Demobilize) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	have, size := col.units(c.Army)
	training := col.InTraining(c.Army)
	if *have+training == 0 {
		return fmt.Errorf("%s has not got %s", col.Name, unitOf(c.Army))
	}
	n := math.Mod(*have+training, size)
	if n == 0 {
		n = size
	}
	for n > 0 && training > 0 {
		last := -1
		for i, t := range col.Training {
			if t.Army == c.Army && (last < 0 || t.Ready >= col.Training[last].Ready) {
				last = i
			}
		}
		t := &col.Training[last]
		out := min(n, t.People)
		col.comeHome(out)
		if t.Reserve {
			*col.reserve(c.Army) += out
		}
		n, training = n-out, training-out
		if t.People -= out; t.People == 0 {
			col.Training = slices.Delete(col.Training, last, last+1)
		}
	}
	for _, o := range col.force(unitOf(c.Army)).take(n) {
		to := col
		if from := &w.Colonies[o.Colony]; from.Species != col.Species && !from.Gone() {
			to = from // species live apart: they go back to their own people
		}
		to.comeHome(o.Share)
		*to.reserve(c.Army) += o.Share
	}
	return nil
}

// AddRobots appends a robot army or marine battalion to a colony's project
// queue. It takes industry and no people (human).
type AddRobots struct {
	Colony ColonyID
	Army   bool // or marines
}

func (c AddRobots) apply(w *World) error {
	col, err := w.colony(c.Colony)
	switch {
	case err != nil:
		return err
	case !w.Research.Known[TechSwarmRobotics]:
		return fmt.Errorf("robot armies and marines need %s first", Techs[TechSwarmRobotics].Name)
	case c.Army && !col.Type.TakesArmies():
		return fmt.Errorf("%s has no room for an army", col.Name)
	}
	col.Queue = append(col.Queue, BuildItem{Robots: true, Army: c.Army})
	return nil
}

// LoadTroops fills the troop bays of a ship with as many soldiers in units
// Unit, armies only whole, as fit from colony Colony at the same body: those
// trained or built there first, who could join rebels there.
type LoadTroops struct {
	Ship   ShipID
	Colony ColonyID
	Unit   Unit
}

func (c LoadTroops) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col, err := w.docked(s, c.Colony)
	if err != nil {
		return err
	}
	if c.Unit >= numUnits {
		return fmt.Errorf("unknown unit %d", c.Unit)
	}
	from, size := col.force(c.Unit), c.Unit.Size()
	room := math.Floor((s.Stats.Troops-s.Soldiers())/size) * size
	switch {
	case s.Stats.Troops == 0:
		return fmt.Errorf("%s has no troop bays", s.Name)
	case room <= 0:
		return fmt.Errorf("%s has no room for %v: it takes %.0f troop bays", s.Name, c.Unit, size/ShipComponents[CompTroopBay].Troops)
	case *from.n == 0:
		return fmt.Errorf("%s has not got %v", col.Name, c.Unit)
	}
	s.force(c.Unit).add(from.take(min(room, *from.n)))
	return nil
}

// LandTroops stations the soldiers aboard a ship at colony Colony of ours at
// the same body.
type LandTroops struct {
	Ship   ShipID
	Colony ColonyID
}

func (c LandTroops) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col, err := w.docked(s, c.Colony)
	if err != nil {
		return err
	}
	switch {
	case s.Soldiers() == 0:
		return fmt.Errorf("%s carries no soldiers", s.Name)
	case s.Army+s.RobotArmy > 0 && !col.Type.TakesArmies():
		return fmt.Errorf("%s has no room for an army", col.Name)
	}
	for u := range numUnits {
		col.force(u).add(s.force(u).take(*s.force(u).n))
	}
	return nil
}

// SetTroopDrop sets whether the soldiers aboard a ship land at an enemy colony
// it orbits by themselves, or only on order, see DropTroops. With Hold it also
// calls back those who fight there.
type SetTroopDrop struct {
	Ship ShipID
	Hold bool
}

func (c SetTroopDrop) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if s.Stats.Troops == 0 {
		return fmt.Errorf("%s has no troop bays", s.Name)
	}
	s.HoldTroops, s.Drop = c.Hold, false
	return nil
}

// DropTroops lands the soldiers aboard a ship at the enemy colony it orbits, as
// soon as nothing stops them.
type DropTroops struct{ Ship ShipID }

func (c DropTroops) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if err := w.CanDrop(s); err != nil {
		return err
	}
	s.Drop = true
	return nil
}

// CanDrop reports why ship s has no soldiers to land at an enemy colony where it
// is, or nil. Whether they can land yet is up to DropSite.
func (w *World) CanDrop(s *Ship) error {
	switch {
	case s.Trip != nil:
		return fmt.Errorf("%s is under way", s.Name)
	case !s.lands():
		return fmt.Errorf("%s has no soldiers to land", s.Name)
	case w.enemyAt(s.Body) == nil:
		return fmt.Errorf("no enemy colony is at %s", w.Bodies[s.Body].Name)
	}
	return nil
}

// DropSite returns the enemy colony at body b that our soldiers land at, or nil,
// and what stops them, or "".
func (w *World) DropSite(b BodyID) (c *Colony, stop string) {
	switch c = w.enemyAt(b); {
	case c == nil:
	case w.hostileAt(b):
		stop = "an enemy fleet is there"
	case len(w.enemyLasersAt(b)) > 0:
		stop = "a defense laser there still fires"
	}
	return c, stop
}
