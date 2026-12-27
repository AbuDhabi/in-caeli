package sim

import (
	"fmt"
	"math"
	"slices"
)

// Militia, armies and marines (human). See docs/design/ships.md#armed-forces.
const (
	ArmySize    = 1e6 // people in an army
	MarineSize  = 1e3 // people in a marine battalion
	maxSoldiers = 0.1 // most of a colony's people it can have under arms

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

// landing returns the strength of an army and marines (soldiers) that fight at
// colony c, before technology.
func landing(c *Colony, army, marines float64) float64 {
	if c.Type.TakesArmies() {
		return armyStrength*army + marineStrength*marines
	}
	return marineSpace * marines
}

// Soldiers returns the soldiers aboard s.
func (s *Ship) Soldiers() float64 { return s.Army + s.Marines }

// loseSoldiers takes a share of the soldiers aboard s.
func (s *Ship) loseSoldiers(share float64) {
	s.Army, s.Marines = fallen(s.Army, share), fallen(s.Marines, share)
}

// fallen returns what is left of n soldiers after a share fell: whole people.
func fallen(n, share float64) float64 { return math.Floor(n*(1-min(1, share)) + 1e-6) }

// fort multiplies the strength of the defenders of colony c with
// fortifications, their decadence and the boldness of their species.
func (w *World) fort(c *Colony) float64 {
	f := w.moraleFactor(c) * (1 + riskStrength*w.trait(c, Risk))
	if c.Has(Fortifications) {
		f *= garrisonFort
	}
	return f
}

// fullMilitia returns the strength of the militia of colony c without losses,
// in a civil war that of the government,
// or of the machines that hold it.
func (w *World) fullMilitia(c *Colony) float64 {
	return garrisonPeople*(1-c.rebels())*float64(c.Population())*w.fort(c) + c.Machines
}

// militia returns what is left of fullMilitia.
func (w *World) militia(c *Colony) float64 { return max(0, w.fullMilitia(c)-c.GarrisonLoss) }

// garrison returns the strength that defends colony c, before technology: its
// militia, and the armies and marines stationed there.
func (w *World) garrison(c *Colony) float64 {
	return w.militia(c) + landing(c, c.Army, c.Marines)*w.fort(c)
}

// Garrison returns the strength of the forces that hold colony c, before
// technology.
func (w *World) Garrison(c *Colony) float64 { return w.garrison(c) }

// Militia returns how many people of colony c fight in its militia now.
func (w *World) Militia(c *Colony) float64 { return (w.militia(c) - c.Machines) / w.fort(c) }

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
	c.takePeople(int64(math.Round(militia)))
	c.Army, c.Marines = fallen(c.Army, share), fallen(c.Marines, share)
}

// units returns the soldiers of the armies or the marines of colony c, and the
// size of one unit of them.
func (c *Colony) units(army bool) (n *float64, size float64) {
	if army {
		return &c.Army, ArmySize
	}
	return &c.Marines, MarineSize
}

// Origin is the share of some soldiers who were trained at a colony. In lists
// that go from one force to another, it is their number.
type Origin struct {
	Colony ColonyID
	Share  float64
}

// force is the armies or the marines at a colony or aboard a ship, with where
// they were trained: in a civil war, only those trained there join the rebels
// (human).
type force struct {
	n    *float64  // soldiers
	from *[]Origin // the shares trained elsewhere than at home
	home ColonyID
}

func (c *Colony) force(army bool) force {
	if army {
		return force{&c.Army, &c.ArmyFrom, c.ID}
	}
	return force{&c.Marines, &c.MarinesFrom, c.ID}
}

// force returns the soldiers aboard s. Those of saves from before their origin
// counted are from the home world.
func (s *Ship) force(army bool) force {
	if army {
		return force{&s.Army, &s.ArmyFrom, 0}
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

func (c *Colony) soldiers(army bool) float64 { return *c.force(army).n }

// Offworld returns the share of the armies, or marines, stationed at colony c
// that were trained elsewhere. They never join rebels.
func (c *Colony) Offworld(army bool) float64 {
	f := c.force(army)
	if *f.n == 0 {
		return 0
	}
	return 1 - f.people()[0].Share / *f.n
}

func unitName(army bool) string {
	if army {
		return "an army"
	}
	return "a marine battalion"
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
			c.force(army).add([]Origin{{c.ID, n}})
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
	c.Army, c.Marines, c.ArmyReserve, c.MarineReserve = 0, 0, 0, 0
	c.ArmyFrom, c.MarinesFrom = nil, nil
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
	if err := w.humansOnly(col); err != nil {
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
		return fmt.Errorf("%s has too few people for %s: at most a tenth of them can be soldiers", col.Name, unitName(c.Army))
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
	if err := w.humansOnly(col); err != nil {
		return err
	}
	have, size := col.units(c.Army)
	training := col.InTraining(c.Army)
	if *have+training == 0 {
		return fmt.Errorf("%s has not got %s", col.Name, unitName(c.Army))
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
	col.comeHome(n)
	col.force(c.Army).take(n)
	*col.reserve(c.Army) += n
	return nil
}

// LoadTroops fills the troop bays of a ship with marines, or with as many
// whole armies as fit, from colony Colony at the same body: those trained there
// first, who could join rebels there.
type LoadTroops struct {
	Ship   ShipID
	Colony ColonyID
	Army   bool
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
	have, size := col.units(c.Army)
	room := math.Floor((s.Stats.Troops-s.Soldiers())/size) * size
	switch {
	case s.Stats.Troops == 0:
		return fmt.Errorf("%s has no troop bays", s.Name)
	case room <= 0:
		return fmt.Errorf("%s has no room for %s: it takes %.0f troop bays", s.Name, unitName(c.Army), size/ShipComponents[CompTroopBay].Troops)
	case *have == 0:
		return fmt.Errorf("%s has not got %s", col.Name, unitName(c.Army))
	}
	s.force(c.Army).add(col.force(c.Army).take(min(room, *have)))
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
	case s.Army > 0 && !col.Type.TakesArmies():
		return fmt.Errorf("%s has no room for an army", col.Name)
	}
	for _, army := range []bool{true, false} {
		col.force(army).add(s.force(army).take(*s.force(army).n))
	}
	return nil
}
