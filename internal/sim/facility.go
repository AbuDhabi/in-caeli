package sim

// FacilityType is a kind of facility.
type FacilityType uint8

// The facilities of the old design that are left. The 11 yes-or-no
// facilities of docs/design/economy.md#facilities replace them in roadmap
// M14.4, habitats become colonies of their own in M14.6.
const (
	HabitatModule FacilityType = iota
	Shipyard
	Defense
	AdminCenter
	RelayStation
	Terraformer
	CompactHabitat // unpacked from a colony module in orbit
	CompactRelay   // unpacked from a founding ship's relay
	SailLaser      // pushes ships with a laser sail
	InflatableHabitat
	HollowAsteroid // a habitat carved out of a belt's rocks
	Arcology
	ONeillCylinder
	LaserBattery
	OrbitalFortress
	Minefield // used up by the fleet it hits
	AutomatedMine
	AutomatedFactory
	AutomatedLab

	NumFacilityTypes
)

// FacilityInfo describes a facility type.
type FacilityInfo struct {
	Name    string
	Points  float64 // industry points to build one: one per 200 t it weighed in the old design
	Housing float64 // people it houses
	Single  bool    // a colony has at most one
	InBelt  bool    // carved out of a belt's rocks: stands only there
	KitOnly bool    // only founding ships bring it; it cannot be built unless a technology unlocks it
}

// HabitatCapacity is how many people one habitat module houses.
const HabitatCapacity = 1e6

// CompactScale is how many compact facilities make one full one. A compact
// habitat houses 10 000 people: a colony module's colonists, the crew and
// some growth.
const CompactScale = 100

// Facilities is the facility table, indexed by FacilityType.
var Facilities = [NumFacilityTypes]FacilityInfo{
	HabitatModule:     {Name: "habitat module", Points: 43750, Housing: HabitatCapacity},
	Shipyard:          {Name: "shipyard", Points: 52500, Single: true},
	Defense:           {Name: "defense", Points: 52500},
	AdminCenter:       {Name: "administrative center", Points: 35000, Single: true},
	RelayStation:      {Name: "relay station", Points: 175},
	Terraformer:       {Name: "terraformer", Points: 52500},
	CompactHabitat:    {Name: "compact habitat module", Points: 440, Housing: HabitatCapacity / CompactScale, KitOnly: true},
	CompactRelay:      {Name: "compact relay station", Points: 2, KitOnly: true},
	SailLaser:         {Name: "laser sail station", Points: 36000, Single: true},
	InflatableHabitat: {Name: "inflatable habitat", Points: 7500, Housing: HabitatCapacity},
	HollowAsteroid:    {Name: "hollow asteroid habitat", Points: 5000, Housing: HabitatCapacity, InBelt: true},
	Arcology:          {Name: "arcology", Points: 282500, Housing: 10 * HabitatCapacity},
	ONeillCylinder:    {Name: "O'Neill cylinder", Points: 1660000, Housing: 50 * HabitatCapacity},
	LaserBattery:      {Name: "planetary laser battery", Points: 62500},
	OrbitalFortress:   {Name: "orbital fortress", Points: 210000},
	Minefield:         {Name: "minefield", Points: 6000},
	AutomatedMine:     {Name: "automated mine", Points: 13750, Single: true},
	AutomatedFactory:  {Name: "automated factory", Points: 40750, Single: true},
	AutomatedLab:      {Name: "automated research lab", Points: 15250, Single: true},
}

func (f FacilityType) String() string { return Facilities[f].Name }
