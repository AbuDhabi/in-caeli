package sim

import "slices"

// ColonyID identifies a colony. It is the colony's index in World.Colonies.
type ColonyID int32

// ColonyType is the kind of colony.
type ColonyType uint8

const (
	Surface ColonyType = iota // on a world with a solid surface
	Habitat                   // in orbit, or in a belt
)

var colonyTypeNames = [...]string{"surface colony", "orbital habitat"}

func (t ColonyType) String() string { return colonyTypeNames[t] }

// Facility is a group of identical facilities in a colony.
type Facility struct {
	Type  FacilityType
	Count int
}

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
	Facilities []Facility // sorted by type
	Pops       []Pop
	Queue      []BuildItem
	ShipQueue  []ShipOrder

	Allocation                     AutoMode         // of the job targets
	Target                         [NumJobs]float64 // share of the workers wanted in each job; sums to 1
	Share                          [NumJobs]float64 // share of them there now
	IndustryWeight, ResearchWeight float64          // how the automatic targets split what the needs leave

	Owner        PolityID // 0 is the player
	Stability    float64  // 0 to 100
	Unrest       UnrestStage
	SecedeMonths int  // months in a row in the secession stage
	Failing      bool // life support covers less than the need; checked daily

	Blockaded      bool    // an enemy fleet is in orbit; set daily
	DefenseDamage  float64 // points of damage taken by defense installations since the last one fell
	FortressDamage float64 // the same for orbital fortresses
	LaserDamage    float64 // and for planetary laser batteries
	GarrisonLoss   float64 // soldiers lost since the garrison last recovered

	Uprising *Uprising // machines at war with the people here, or nil
	Machines bool      // machines hold the colony and killed its people

	Construction  AutoMode                     // of the construction queue
	Proposals     []BuildItem                  // Advised mode: items proposed for the queue
	Migration     MigrationRole                // for automated resettlement
	Terraform     [NumTerraformOptions]float64 // how its terraformers share out, by weight
	AtmTarget     float64                      // atm, target of the atmosphere option; 0 means DefaultAtmTarget
	HideTerraform bool                         // F4 shows the terraforming weights collapsed; a display choice kept with the save
	HideBuild     bool                         // F4 shows the build buttons collapsed; a display choice kept with the save
	HideQueue     bool                         // F4 shows the queue collapsed; a display choice kept with the save
	Decadence     float64                      // 0 to 1; see demography.go
	VolcanoUntil  Time                         // a volcanic winter raises the life support need until then
	FlareUntil    Time                         // a stellar flare keeps industry and research down until then
	Milestone     int64                        // last population milestone reported, people
}

// Population returns the number of people in the colony.
func (c *Colony) Population() int64 {
	var n int64
	for _, p := range c.Pops {
		n += p.Size
	}
	return n
}

// Count returns how many facilities of type t the colony has.
func (c *Colony) Count(t FacilityType) int {
	for _, f := range c.Facilities {
		if f.Type == t {
			return f.Count
		}
	}
	return 0
}

// addFacilities adds n facilities, keeping the slice sorted.
func (c *Colony) addFacilities(t FacilityType, n int) {
	i, ok := slices.BinarySearchFunc(c.Facilities, t, func(f Facility, t FacilityType) int { return int(f.Type) - int(t) })
	if !ok {
		c.Facilities = slices.Insert(c.Facilities, i, Facility{Type: t})
	}
	c.Facilities[i].Count += n
}

// capacity returns how many people the colony holds: on a world by its
// size, in a habitat by its housing.
func (c *Colony) capacity(w *World) float64 {
	if c.Type == Surface {
		r := w.Bodies[c.Body].Radius / EarthRadius
		return peoplePerEarth * r * r * w.Modifier(ModOutdoors)
	}
	n := 0.0
	for _, f := range c.Facilities {
		n += Facilities[f.Type].Housing * float64(f.Count)
	}
	return n
}

// Starting values for the home colony.
const (
	homePopulation = 8e9 // people
	homeDecadence  = 0.1
)

// homeFacilities is the starting facility set of the home colony.
var homeFacilities = []Facility{{Type: Shipyard, Count: 1}, {Type: AdminCenter, Count: 1}}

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
		Facilities:   slices.Clone(homeFacilities),
		Decadence:    homeDecadence,
		Stability:    70,
		Construction: Automatic,
		Milestone:    milestoneBelow(homePopulation),
	})
	w.grantStartingTechs()
	w.Classes = StartingClasses()
	w.startSurveys()
	w.SurveyAuto.Mode = Automatic
	w.DefenseAuto.Mode = Automatic
	w.Resettlement.Mode = Automatic
	w.DesignAuto = Advised
	w.startPolitics()
	w.Politics.Auto.Mode = Automatic
	w.startJobs(&w.Colonies[id])
	return id
}

// Housing returns how many people colony c houses.
func (w *World) Housing(c *Colony) float64 { return c.capacity(w) }

// capital returns the colony on the home world.
func (w *World) capital() *Colony {
	if c := w.ColonyAt(w.Home); c != nil && c.Owner == 0 {
		return c
	}
	return nil
}
