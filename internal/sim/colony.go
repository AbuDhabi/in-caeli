package sim

import "math"

// ColonyID identifies a colony. It is the colony's index in World.Colonies.
type ColonyID int32

// ColonyType is the kind of colony.
type ColonyType uint8

// Surface is a colony on a world with a solid surface, at most one per
// world. The others are orbital habitats, any number per body; see
// docs/design/ships.md#orbital-habitats.
const (
	Surface ColonyType = iota
	StandardHabitat
	RotatingHabitat
	InflatableHabitat
	AsteroidHabitat
	ONeillCylinder
	McKendreeCylinder

	NumColonyTypes
)

func (t ColonyType) String() string { return Habitats[t].Name }

// Pop is a group of people in one colony who share a species.
// TODO(M6): faction mix.
type Pop struct {
	Species string
	Size    int64   // people
	Growth  float64 // people born less died that do not yet make a whole person, -0.5 to 0.5
}

// Colony is anything the player builds on or around a body.
type Colony struct {
	ID         ColonyID
	Name       string
	Body       BodyID
	Type       ColonyType
	Facilities [NumFacilityTypes]bool // which ones stand here
	Outpost    bool                   // a deployed terraformer: its processor needs no people, and only a colony ship makes room for some
	Pops       []Pop
	Queue      []BuildItem // facilities and ships, built in this order

	Allocation                     AutoMode         // of the job targets
	Target                         [NumJobs]float64 // share of the workers wanted in each job; sums to 1
	Locked                         [NumJobs]bool    // targets that stay when the player changes another
	Share                          [NumJobs]float64 // share of them there now
	WorldShare                     [NumJobs]float64 // Share before a habitat left its world, for the next one
	IndustryWeight, ResearchWeight float64          // how the automatic targets split what the needs leave

	Infrastructure float64 `json:"Space"` // people a surface colony has it for; under its old name in saves

	Goods, Foreign float64 // t of trade goods in store: its own, and those of other worlds

	TowedBy ShipID // tug that has this habitat in tow, or 0

	Owner     PolityID // 0 is the player
	Species   PolityID // the polity whose species lives here; 0 for humans
	Settled   bool     // people of that species came here on our ships; we did not conquer or uplift them
	Stability float64  // 0 to 100
	Unrest    UnrestStage
	Faction   Faction // in power here
	Loyalty   float64 // of the local government to the central one, 0 to 100
	Natives   float64 // share of the people who were born here, 0 to 1
	Failing   bool    // life support covers less than the need; checked daily

	Blockaded                  bool       // an enemy fleet is in orbit; set daily
	Fighting                   bool       // a colony at war with it is on the same world; set daily, for ours
	LaserDamage                float64    // points of damage the defense laser has taken
	Bombarded                  Time       // the last day it was bombarded from orbit
	Damage                     float64    // share of a habitat's living space that bombardment destroyed
	Defiant                    bool       // its people fight on after their defenders fell: they cannot be ruled
	GarrisonLoss               float64    // strength the militia lost since it last recovered
	Army                       float64    // soldiers of the armies stationed here; not among Pops
	Marines                    float64    // soldiers of the marine battalions stationed here; not among Pops
	RobotArmy, RobotMarines    float64    // soldiers of the robot armies and marine battalions stationed here; not people
	ArmyFrom, MarinesFrom      []Origin   // the shares of them trained elsewhere
	RobotArmyFrom              []Origin   // the shares of them built elsewhere
	RobotMarinesFrom           []Origin   //
	Training                   []Training // people who are becoming soldiers; not among Pops
	ArmyReserve, MarineReserve float64    // citizens who were soldiers, among Pops

	Uprising *Uprising // machines at war with the people here, or nil
	CivilWar *CivilWar // rebels at war with the government here, or nil
	Machines float64   // strength of the machines that hold the colony and killed its people; 0 if none do

	Construction  AutoMode                  // of the construction queue
	Proposals     []BuildItem               // Advised mode: items proposed for the queue
	Migration     MigrationRole             // for automated resettlement
	Air           [NumAirTargets]AirSetting // targets of its atmospheric processor
	FieldOff      bool                      // the player switched its magnetic field generator off
	HideTerraform bool                      // F4 shows the terraforming section collapsed; a display choice kept with the save
	HideBuild     bool                      // F4 shows the build buttons collapsed; a display choice kept with the save
	HideQueue     bool                      // F4 shows the queue collapsed; a display choice kept with the save
	Decadence     float64                   // 0 to 1; see demography.go
	Outrage       float64                   // loyalty lost over the bombardment of people, points; fades
	GrudgeUntil   Time                      // a denied demand or a conquest costs loyalty until then, less and less
	DemandUntil   Time                      // its demand for independence must be answered by then; 0 without one
	NextDemand    Time                      // no demand before
	NextCoup      Time                      // no coup is attempted before; 0 if none ever was
	NextCivilWar  Time                      // no civil war begins before
	VolcanoUntil  Time                      // a volcanic winter raises the life support need until then
	FlareUntil    Time                      // a stellar flare keeps industry and research down until then
	Milestone     int64                     // last population milestone reported, people

	Silent *Silence[Colony] // out of contact since then, or nil in contact; set every tick
}

// Population returns the number of people in the colony.
func (c *Colony) Population() int64 {
	var n int64
	for _, p := range c.Pops {
		n += p.Size
	}
	return n
}

// Infrastructure (human). See docs/design/economy.md#infrastructure.
const (
	infraMargin   = 1.1  // of a new colony, against the people its ship could bring
	infraPerPoint = 100  // people that an industry point builds infrastructure for
	infraGain     = 0.25 // output that all of it adds on a habitable world
	infraDecay    = 0.2  // share of it lost a year at its maximum
	infraSteep    = 4    // power of its level that the share lost goes with
)

// NeedsSpace reports whether colony c is on a world without habitability, so
// that it holds only as many people as it has infrastructure for.
func (w *World) NeedsSpace(c *Colony) bool {
	return c.Type == Surface && w.habitability(c) == 0
}

// InfrastructureLevel returns how complete colony c's infrastructure is, from
// 0 to 1, where it covers all the people that the world can hold.
func (w *World) InfrastructureLevel(c *Colony) float64 {
	if c.Type != Surface {
		return 0
	}
	return min(1, c.Infrastructure/c.maxPeople(w))
}

// InfrastructureGain returns what infrastructure multiplies the output of
// every job at colony c by: only habitable worlds gain (human).
func (w *World) InfrastructureGain(c *Colony) float64 {
	if w.NeedsSpace(c) {
		return 1
	}
	return 1 + infraGain*w.InfrastructureLevel(c)
}

// InfrastructureLoss returns the infrastructure, in people, that decays at
// colony c in a year. On a world without habitability, life support keeps up
// what the people there use (human).
func (w *World) InfrastructureLoss(c *Colony) float64 {
	idle := c.Infrastructure
	if w.NeedsSpace(c) {
		idle = max(0, idle-float64(c.Population()))
	}
	return idle * infraDecay * math.Pow(w.InfrastructureLevel(c), infraSteep)
}

// InfrastructureBuilt returns the infrastructure, in people, that colony c's
// industry builds in a year in which nothing else needs it.
func (w *World) InfrastructureBuilt(c *Colony) float64 {
	return infraPerPoint * w.IndustryPoints(c) * daysPerYear
}

// buildInfrastructure runs daily: colony c's infrastructure decays, and the
// industry points that its projects left over build more. A habitat has none:
// they repair what bombardment destroyed.
func (w *World) buildInfrastructure(c *Colony, points float64) {
	if c.Outpost {
		return // only a colony ship brings any (human)
	}
	if c.Type != Surface {
		c.Damage = max(0, c.Damage-points/Habitats[c.Type].Points)
		return
	}
	if c.Infrastructure == 0 { // a save from before infrastructure, or a new colony of others
		c.Infrastructure = float64(c.Population())
	}
	c.Infrastructure += infraPerPoint*points - w.InfrastructureLoss(c)/daysPerYear
	c.Infrastructure = min(c.Infrastructure, c.maxPeople(w))
}

// capacity returns how many people the colony holds: maxPeople, or those it
// has infrastructure for if it needs that. A deployed terraformer has no room.
func (c *Colony) capacity(w *World) float64 {
	if c.Outpost {
		return 0
	}
	if w.NeedsSpace(c) {
		return min(c.Infrastructure, c.maxPeople(w))
	}
	return c.maxPeople(w)
}

// maxPeople returns how many people the colony can hold at most: on a world
// by its size, in a habitat by its type and what is left of it. Aliens under
// their own government do without our technology.
func (c *Colony) maxPeople(w *World) float64 {
	switch {
	case c.Type != Surface:
		return Habitats[c.Type].People * (1 - c.Damage)
	case w.alienRun(c):
		return peoplePerEarth * w.Bodies[c.Body].area()
	}
	return peoplePerEarth * w.Bodies[c.Body].area() * w.Modifier(ModOutdoors)
}

// Starting values for the home colony.
const (
	homePopulation = 8e9 // people
	homeDecadence  = 0.1
)

// homeFacilities is the starting facility set of the home colony (human).
var homeFacilities = [NumFacilityTypes]bool{Relay: true, Shipyard: true, Refinery: true}

// FoundHomeColony creates the home colony on body w.Home with the starting
// population and facilities.
func (w *World) FoundHomeColony() ColonyID {
	id := ColonyID(len(w.Colonies))
	w.Colonies = append(w.Colonies, Colony{
		ID:           id,
		Name:         w.Bodies[w.Home].Name,
		Body:         w.Home,
		Type:         Surface,
		Pops:         []Pop{{Species: "human", Size: homePopulation}},
		Facilities:   homeFacilities,
		Decadence:    homeDecadence,
		Stability:    70,
		Loyalty:      100,
		Natives:      1,
		Construction: Automatic,
		Milestone:    milestoneBelow(homePopulation),

		Infrastructure: homePopulation,
	})
	w.grantStartingTechs()
	w.Classes = StartingClasses()
	w.startSurveys()
	w.SurveyAuto.Mode = Automatic
	w.DefenseAuto.Mode = Automatic
	w.TowingAuto.Mode = Automatic
	w.Resettlement.Mode = Automatic
	w.TradeAuto.Mode = Automatic
	w.DesignAuto = Advised
	w.PoliticsAuto = Advised
	w.startJobs(&w.Colonies[id])
	return id
}

// Housing returns how many people colony c houses.
func (w *World) Housing(c *Colony) float64 { return c.capacity(w) }

// Capital returns the colony the government sits in: the home world or, if
// that has fallen or died out, the player's most populous colony, of humans if
// there is one. It is nil if the player has no colony.
func (w *World) Capital() *Colony {
	if c := w.SurfaceColony(w.Home); c != nil && c.Owner == 0 && c.Population() > 0 {
		return c
	}
	var best *Colony
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && (best == nil || best.Species != 0 && c.Species == 0 || (best.Species != 0 || c.Species == 0) && c.Population() > best.Population()) {
			best = c
		}
	}
	return best
}
