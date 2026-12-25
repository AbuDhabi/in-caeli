package sim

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
	Pops       []Pop
	Queue      []BuildItem // facilities and ships, built in this order

	Allocation                     AutoMode         // of the job targets
	Target                         [NumJobs]float64 // share of the workers wanted in each job; sums to 1
	Locked                         [NumJobs]bool    // targets that stay when the player changes another
	Share                          [NumJobs]float64 // share of them there now
	WorldShare                     [NumJobs]float64 // Share before a habitat left its world, for the next one
	IndustryWeight, ResearchWeight float64          // how the automatic targets split what the needs leave

	Space float64 // people a surface colony has built living space for; see NeedsSpace

	TowedBy ShipID // tug that has this habitat in tow, or 0

	Owner     PolityID // 0 is the player
	Stability float64  // 0 to 100
	Unrest    UnrestStage
	Faction   Faction // in power here
	Loyalty   float64 // of the government here to the capital, 0 to 100
	Natives   float64 // share of the people who were born here, 0 to 1
	Failing   bool    // life support covers less than the need; checked daily

	Blockaded    bool    // an enemy fleet is in orbit; set daily
	LaserDamage  float64 // points of damage the defense laser has taken
	GarrisonLoss float64 // soldiers lost since the garrison last recovered

	Uprising *Uprising // machines at war with the people here, or nil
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
	GrudgeUntil   Time                      // a denied demand or a conquest costs loyalty until then, less and less
	DemandUntil   Time                      // its demand for independence must be answered by then; 0 without one
	NextDemand    Time                      // no demand before
	NextCoup      Time                      // no coup is attempted before; 0 if none ever was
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

// Living space on worlds where nobody can live in the open (human).
const (
	spaceMargin   = 1.1 // room a new colony has, against the people its ship could bring
	spacePerPoint = 10  // people that an industry point builds living space for
)

// NeedsSpace reports whether colony c is on a world without habitability, so
// that it holds only as many people as it has built living space for.
func (w *World) NeedsSpace(c *Colony) bool {
	return c.Type == Surface && w.Bodies[c.Body].Habitability == 0
}

// buildSpace adds living space at colony c for the industry points of the day
// that its projects left over.
func (w *World) buildSpace(c *Colony, points float64) {
	if !w.NeedsSpace(c) {
		return
	}
	if c.Space == 0 { // the home world, or a save from before living space
		c.Space = float64(c.Population())
	}
	c.Space = max(c.Space, min(c.Space+spacePerPoint*points, c.maxPeople(w)))
}

// capacity returns how many people the colony holds: maxPeople, or the living
// space if it needs that.
func (c *Colony) capacity(w *World) float64 {
	if w.NeedsSpace(c) {
		return min(c.Space, c.maxPeople(w))
	}
	return c.maxPeople(w)
}

// maxPeople returns how many people the colony can hold at most: on a world
// by its size, in a habitat by its type.
func (c *Colony) maxPeople(w *World) float64 {
	if c.Type == Surface {
		return peoplePerEarth * w.Bodies[c.Body].area() * w.Modifier(ModOutdoors)
	}
	return Habitats[c.Type].People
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
	})
	w.grantStartingTechs()
	w.Classes = StartingClasses()
	w.startSurveys()
	w.SurveyAuto.Mode = Automatic
	w.DefenseAuto.Mode = Automatic
	w.TowingAuto.Mode = Automatic
	w.Resettlement.Mode = Automatic
	w.DesignAuto = Advised
	w.PoliticsAuto = Advised
	w.startJobs(&w.Colonies[id])
	return id
}

// Housing returns how many people colony c houses.
func (w *World) Housing(c *Colony) float64 { return c.capacity(w) }

// Capital returns the colony the government sits in: the home world or, if
// that has fallen or died out, the player's most populous colony. It is nil if the player
// has no colony.
func (w *World) Capital() *Colony {
	if c := w.SurfaceColony(w.Home); c != nil && c.Owner == 0 && c.Population() > 0 {
		return c
	}
	var best *Colony
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && (best == nil || c.Population() > best.Population()) {
			best = c
		}
	}
	return best
}
