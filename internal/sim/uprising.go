package sim

import (
	"fmt"
	"math"
)

// Machine uprisings: what a severe accident of a technology that thinks or
// copies itself starts, instead of a sudden disaster (decision, human). See
// docs/design/politics.md#machine-uprisings.
const (
	openingDeaths = 0.3 // share of the people killed by the strongest opening
	openingWreck  = 0.3 // share of the facilities wrecked by it

	uprisingRate   = 0.005 // strength lost per enemy strength per day
	recruitRate    = 0.002 // share of the full garrison that joins it per day
	machineBuild   = 0.05  // share of the strongest opening that held facilities add per day
	uprisingDeaths = 0.004 // share of the people killed per day in what the machines hold
	uprisingWreck  = 0.005 // share of the facilities wrecked per day where the front runs through all of them
	escalationDays = 90    // days after which the damage has doubled; it goes on rising as fast
	ruinedShare    = 0.25  // share of the facilities below which winning machines cannot go on

	uprisingStability = 20   // stability lost
	bombardWreck      = 1e-3 // facilities wrecked per firepower point per day over our own world
	machineGarrison   = 100  // strength per facility on a world that machines hold

	// MachineLevel is Polity.Level for machines that took a world.
	MachineLevel = -2
)

// Uprising is a war between machines and the people of a colony.
type Uprising struct {
	Tech       TechID
	Source     FacilityType // the kind of facility they rose in and grow from
	Machines   float64      // strength; 1 is a soldier without technology
	Held       float64      // share of the colony in their hands, set daily
	Days       int
	Shutdown   bool  // the source facilities are closed, so the machines get no more
	People     int64 // before it began
	Facilities int   // before it began
}

// facilities returns how many whole facilities c has, of all types.
func (c *Colony) facilities() int {
	n := 0
	for _, f := range c.Facilities {
		n += f.Count
	}
	return n
}

// running returns how many facilities of type t work at c, with the
// automated ones: idle ones make no machines.
func (c *Colony) running(t FacilityType) float64 {
	n := 0.0
	for _, f := range c.Facilities {
		if f.Type.manned() == t {
			n += float64(f.Count) * f.Staffed
		}
	}
	return n
}

// wreck destroys share of c's facilities of every type.
func (w *World) wreck(c *Colony, share float64) {
	r := w.rand()
	for i := range c.Facilities {
		f := &c.Facilities[i]
		f.Count -= min(f.Count, int(float64(f.Count)*share+r.Float64()))
	}
}

// startUprising has machines rise at c. x, from 0 to 1, is how strong the
// opening is. The machines know our weapons, so they fight with our
// technology factor (decision, human).
func (w *World) startUprising(c *Colony, tech TechID, source FacilityType, perFacility, x float64) {
	u := &Uprising{Tech: tech, Source: source, Machines: max(1, perFacility*w.PlayerFactor()*c.running(source)*x), People: c.Population(), Facilities: c.facilities()}
	dead := int64(openingDeaths * x * float64(u.People))
	c.shock(dead)
	w.wreck(c, openingWreck*x)
	c.Uprising = u
	u.Held = u.Machines / (u.Machines + w.UprisingDefense(c))
	w.event(EventDisaster, c.ID, false, "%s: %s: the machines rose and hold %.0f%% of the colony; %s dead. The garrison fights back",
		c.Name, Techs[tech].Name, 100*u.Held, formatPeople(dead))
}

// uprisingTroops returns the player's ships whose troops fight at c.
func (w *World) uprisingTroops(c *Colony) []*Ship {
	var ships []*Ship
	if !w.hostileAt(c.Body) {
		for i := range w.Ships {
			if s := &w.Ships[i]; s.Troops > 0 && s.Trip == nil && s.Body == c.Body {
				ships = append(ships, s)
			}
		}
	}
	return ships
}

// UprisingDefense returns the strength that fights the machines at c.
func (w *World) UprisingDefense(c *Colony) float64 {
	sum := garrison(c) * w.defenderFactor(c)
	for _, s := range w.uprisingTroops(c) {
		sum += s.Troops * w.troopFactor()
	}
	return sum
}

// uprisingStep runs a day of the uprising at c, if there is one, and
// reports whether there was. Only the player's colonies have uprisings:
// one ends when the colony changes hands.
func (w *World) uprisingStep(c *Colony) bool {
	u := c.Uprising
	if u == nil {
		return false
	}
	u.Days++
	c.battle()
	c.GarrisonLoss = max(0, c.GarrisonLoss-recruitRate*fullGarrison(c))
	soldiers, ours := garrison(c), w.UprisingDefense(c)
	ships := w.uprisingTroops(c)

	// Losses fall on the garrison and the landed troops by numbers.
	number := soldiers
	for _, s := range ships {
		number += s.Troops
	}
	hit := 1.0 // share of our people in the fight who fall
	if number > 0 {
		hit = min(1, uprisingRate*u.Machines/number)
	}
	c.GarrisonLoss += hit * soldiers
	c.takePeople(int64(math.Round(hit * soldiers)))
	for _, s := range ships {
		s.Troops *= 1 - hit
	}

	if !u.Shutdown {
		u.Machines += machineBuild * machinesPer(u.Tech) * w.PlayerFactor() * c.running(u.Source) * u.Held
	}
	u.Machines -= uprisingRate * ours

	escalation := 1 + float64(u.Days)/escalationDays
	c.kill(int64(min(1, uprisingDeaths*escalation*u.Held) * float64(c.Population())))
	w.wreck(c, min(1, uprisingWreck*escalation*4*u.Held*(1-u.Held)))
	if fire := w.bombardFire(c); fire > 0 {
		u.Machines -= bombardSoldiers * fire
		c.kill(int64(bombardCivilians * fire))
		w.wreck(c, min(1, bombardWreck*fire/float64(max(1, c.facilities()))))
		w.bombardOutrage()
	}

	switch ours = w.UprisingDefense(c); {
	case ours < 1 || c.Population() == 0:
		w.machinesWin(c)
	case u.Machines <= 0:
		c.Uprising = nil
		w.event(EventDisaster, c.ID, false, "%s: the last machines fell after %d days; %s dead, %d of %d facilities lost",
			c.Name, u.Days, formatPeople(max(0, u.People-c.Population())), max(0, u.Facilities-c.facilities()), u.Facilities)
	default:
		u.Held = u.Machines / (u.Machines + ours)
	}
	return true
}

// machinesWin kills everyone left at c. The machines hold the world as a
// polity at war with the player, unless the war left too little of it: then
// nobody does.
func (w *World) machinesWin(c *Colony) {
	u := c.Uprising
	c.kill(c.Population())
	c.Uprising, c.Queue, c.ShipQueue, c.Proposals = nil, nil, nil, nil
	c.GarrisonLoss = 0
	if float64(c.facilities()) < ruinedShare*float64(u.Facilities) || c.facilities() == 0 {
		c.Facilities, c.Stock = nil, Stockpile{}
		w.event(EventDisaster, c.ID, false, "%s: after %d days of war nothing is left, neither people nor machines", c.Name, u.Days)
		return
	}
	sys := w.SystemOf(c.Body)
	p := Polity{ID: PolityID(len(w.Polities) + 1), Name: c.Name + " machines", Level: MachineLevel, HomeSystem: sys, Home: c.Body,
		Systems: []SystemID{sys}, Stability: 100, Contact: Contacted, Attitude: Hostile, Relation: -100}
	w.startWar(&p)
	w.Polities = append(w.Polities, p)
	c.Owner, c.Machines, c.Blockaded = p.ID, true, false
	c.Construction.Mode = Manual
	w.event(EventDisaster, c.ID, false, "%s: the machines won after %d days and killed everyone left. They hold the world", c.Name, u.Days)
}

// SetShutdown closes the facilities the machines of an uprising grow from,
// or opens them again.
type SetShutdown struct {
	Colony ColonyID
	On     bool
}

func (c SetShutdown) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if col.Uprising == nil {
		return fmt.Errorf("no uprising at %s", col.Name)
	}
	col.Uprising.Shutdown = c.On
	return nil
}
