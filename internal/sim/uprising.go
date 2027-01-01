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
	openingWreck  = 0.3 // chance of each facility to be destroyed by it

	uprisingRisk     = 0.002 // a year, for each automated lab and factory
	uprisingTechRisk = 2     // multiplier with the technology that makes them cleverer
	garrisonShare    = 0.1   // share of the militia that the strongest opening has at least

	uprisingRate   = 0.005 // strength lost per enemy strength per day
	recruitRate    = 0.002 // share of the full militia that joins it per day
	machineBuild   = 0.05  // share of the strongest opening that what they hold adds per day
	uprisingDeaths = 0.004 // share of the people killed per day in what the machines hold
	uprisingWreck  = 0.005 // chance of each facility to be destroyed per day where both sides hold half
	escalationDays = 90    // days after which the damage has doubled; it goes on rising as fast

	uprisingStability = 20   // stability lost
	bombardWreck      = 1e-5 // chance per firepower point per day that bombing our own world destroys a facility

	// MachineLevel is Polity.Level for machines that took a world.
	MachineLevel = -2
)

// uprisingSource is an automated facility whose machines can rise up.
type uprisingSource struct {
	Facility FacilityType
	Job      Job     // the work the machines come from
	Tech     TechID  // raises the risk
	Machines float64 // strength of the strongest opening per million workers in Job, before technology
}

var uprisingSources = [...]uprisingSource{
	{AutomatedLab, JobResearch, TechStrongAI, 2400},
	{AutomatedFactory, JobIndustry, TechSelfReplicators, 3500},
}

// Uprising is a war between machines and the people of a colony.
type Uprising struct {
	Source     FacilityType // the facility they rose in
	Machines   float64      // strength; 1 is a soldier without technology
	Held       float64      // share of the colony in their hands, set daily
	Days       int
	Shutdown   bool  // the job they come from is closed, so the machines get no more
	People     int64 // before it began
	Facilities int   // before it began
}

// source returns the entry of the facility the machines rose in.
func (u *Uprising) source() *uprisingSource {
	for i := range uprisingSources {
		if uprisingSources[i].Facility == u.Source {
			return &uprisingSources[i]
		}
	}
	return &uprisingSources[0]
}

// Job returns the job the machines come from.
func (u *Uprising) Job() Job { return u.source().Job }

// strongest returns the strength of the strongest opening from s at c. The
// machines know our weapons, so they fight with our technology factor
// (decision, human).
func (w *World) strongest(c *Colony, s *uprisingSource) float64 {
	return w.PlayerFactor() * max(s.Machines*w.Workers(c)*c.Share[s.Job]/1e6, garrisonShare*w.fullMilitia(c))
}

// startUprising has the machines of s rise at c. x, from 0 to 1, is how
// strong the opening is.
func (w *World) startUprising(c *Colony, s *uprisingSource, x float64) {
	u := &Uprising{Source: s.Facility, Machines: max(1, x*w.strongest(c, s)), People: c.Population(), Facilities: c.FacilityCount()}
	dead := int64(openingDeaths * x * float64(u.People))
	c.shock(dead)
	w.wreck(c, openingWreck*x)
	c.Uprising = u
	u.Held = u.Machines / (u.Machines + w.GroundDefense(c))
	w.event(EventUprising, c.ID, false, "%s: the machines of the %v rose and hold %.0f%% of the colony; %s dead. The garrison fights back",
		c.Name, s.Facility, 100*u.Held, formatPeople(dead))
	w.raise(Luddites, "A technology turned on us")
}

// troopsInOrbit returns the player's ships whose soldiers fight at c.
func (w *World) troopsInOrbit(c *Colony) []*Ship {
	var ships []*Ship
	if !w.hostileAt(c.Body) {
		for i := range w.Ships {
			if s := &w.Ships[i]; s.lands() && s.Trip == nil && s.Body == c.Body {
				ships = append(ships, s)
			}
		}
	}
	return ships
}

// GroundDefense returns the strength that fights machines or rebels at c.
func (w *World) GroundDefense(c *Colony) float64 {
	sum := w.garrison(c) * w.defenderFactor(c)
	for _, s := range w.troopsInOrbit(c) {
		sum += w.landed(c, s.force) * w.troopFactor()
	}
	return sum
}

// loseDefenders takes the same share of all who fight for the government at c:
// militia, armies, robots, marines, and the soldiers on ships in orbit.
func (w *World) loseDefenders(c *Colony, share float64) {
	militia := share * w.militia(c)
	c.GarrisonLoss += militia
	c.takePeople(int64(math.Round(militia)))
	c.loseSoldiers(share)
	for _, s := range w.troopsInOrbit(c) {
		s.loseSoldiers(share)
	}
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
	c.GarrisonLoss = max(0, c.GarrisonLoss-recruitRate*w.fullMilitia(c))
	ours := w.GroundDefense(c)

	// Losses fall on the garrison and the landed troops by numbers.
	number := w.militia(c) + c.Army + c.Marines + c.RobotArmy + c.RobotMarines
	for _, s := range w.troopsInOrbit(c) {
		number += s.Soldiers()
	}
	hit := 1.0 // share of our people in the fight who fall
	if number > 0 {
		hit = min(1, uprisingRate*u.Machines/number)
	}
	w.loseDefenders(c, hit)

	if !u.Shutdown {
		u.Machines += machineBuild * w.strongest(c, u.source()) * u.Held
	}
	u.Machines -= uprisingRate * ours

	escalation := 1 + float64(u.Days)/escalationDays
	c.kill(int64(min(1, uprisingDeaths*escalation*u.Held) * float64(c.Population())))
	w.wreck(c, min(1, uprisingWreck*escalation*4*u.Held*(1-u.Held)))
	if all, aimed := w.bombardFire(c); all+aimed > 0 {
		aside, price := all+bombardAside*aimed, 1.0
		if all == 0 {
			price = bombardAside
		}
		u.Machines -= bombardSoldiers * (all + aimed)
		c.kill(int64(bombardCivilians * aside))
		w.bombedPeople(price)
		w.wreckOne(c, bombardWreck*aside)
	}

	switch ours = w.GroundDefense(c); {
	case ours < 1 || c.Population() == 0:
		w.machinesWin(c)
	case u.Machines <= 0:
		c.Uprising = nil
		c.Facilities[u.Source] = false
		w.event(EventDisaster, c.ID, false, "%s: the last machines fell after %d days; %s dead, %d of %d facilities lost",
			c.Name, u.Days, formatPeople(max(0, u.People-c.Population())), max(0, u.Facilities-c.FacilityCount()), u.Facilities)
	default:
		u.Held = u.Machines / (u.Machines + ours)
	}
	return true
}

// machinesWin kills everyone left at c. The machines hold the world as a
// polity at war with the player, unless no facility stands: then nobody does.
func (w *World) machinesWin(c *Colony) {
	u := c.Uprising
	c.kill(c.Population())
	c.Uprising, c.Queue, c.Proposals = nil, nil, nil
	c.GarrisonLoss, c.Training = 0, nil
	c.standDown()
	if c.FacilityCount() == 0 {
		w.event(EventDisaster, c.ID, false, "%s: after %d days of war nothing is left, neither people nor machines", c.Name, u.Days)
		return
	}
	sys := w.SystemOf(c.Body)
	p := Polity{ID: PolityID(len(w.Polities) + 1), Name: c.Name + " machines", Level: MachineLevel, HomeSystem: sys, Home: c.Body,
		Systems: []SystemID{sys}, Stability: 100, Attitude: Hostile, Relation: -100}
	if c.Silent == nil {
		w.reveal(&p)
	}
	w.Polities = append(w.Polities, p)
	c.Owner, c.Machines, c.Blockaded, c.TowedBy = p.ID, u.Machines, false, 0
	c.Construction = Manual
	w.event(EventDisaster, c.ID, false, "%s: the machines won after %d days and killed everyone left. They hold the world", c.Name, u.Days)
}

// SetShutdown closes the job the machines of an uprising come from, or
// opens it again.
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
