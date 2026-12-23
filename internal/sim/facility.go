package sim

// FacilityType is a kind of facility. The order is the staffing priority:
// when workers are short, earlier types are staffed first. It is also the
// production order, so mines run before the refineries and factories that
// use their output.
type FacilityType uint8

const (
	Farm FacilityType = iota
	NuclearPlant
	Mine
	Refinery
	Factory
	ConstructionYard
	ResearchLab
	School
	HabitatModule
	Shipyard
	Spaceport
	Defense
	AdminCenter
	RelayStation
	Terraformer
	// Added after the others so saves keep their facility numbers.
	SolarPlant
	RenewablePlant
	// Compact facilities: 1/CompactScale of the full ones, brought only by
	// colony modules.
	CompactHabitat
	CompactFarm
	CompactNuclearPlant
	CompactRelay // unpacked from a founding ship's relay, not a colony module
	SailLaser    // pushes ships with a laser sail
	AutomatedMine
	InflatableHabitat
	HollowAsteroid // a habitat carved out of a belt's rocks
	Arcology
	ONeillCylinder
	FermentationPlant // food from volatiles, with few staff but much power
	LaserBattery
	OrbitalFortress
	Minefield // used up by the fleet it hits
	// Without staff; see automatedOf in computing.go.
	AutomatedFactory
	AutomatedLab
	AutomatedYard
	AutomatedNuclearPlant
	AutomatedSolarPlant
	AutomatedRenewablePlant
	SelfContainedFarm // enclosed farm: works at habitability 0, for 5 times a farm's power

	NumFacilityTypes
)

// Category groups facility types for the construction automation policy.
type Category uint8

const (
	CatIndustry Category = iota
	CatHousing
	CatResearch
	CatMilitary

	NumCategories
)

var categoryNames = [NumCategories]string{"industry", "housing", "research", "defense"}

func (c Category) String() string { return categoryNames[c] }

// Amount is an amount of one resource, t.
type Amount struct {
	Resource Resource
	Tonnes   float64
}

// Recipe is what one facility takes and makes per day at full staff and power.
type Recipe struct {
	Inputs []Amount
	Output float64 // t per day of the product
}

// FacilityInfo describes a facility type. Rates are per facility per day at
// full staff and power. See docs/design/economy.md#facility-table.
type FacilityInfo struct {
	Name     string
	Workers  int64      // people for full staff
	Power    float64    // MW used
	Output   float64    // MW a power plant makes at full staff where it is rated; see PlantOutput
	Cost     []Amount   // goods taken when construction starts
	Work     float64    // yard-days: days one construction yard takes to build one
	Housing  float64    // people it houses
	Excavate float64    // t of a belt's unmined deposits it is carved from; it cannot be moved
	Category Category   // for the automation policy
	Products []Resource // allowed products; empty for facilities without one
	// Recipes by product, for facilities that make goods. Mines have no
	// recipe: they take MineOutput(r) / access from the body's deposit.
	Recipes map[Resource]Recipe
	KitOnly bool // only colony ships bring it; it cannot be built unless a technology unlocks it
}

const (
	PowerOutput      = 1000.0 // MW per nuclear plant; solar and renewable plants are rated for Earth's surface
	BaseCrew         = 0.1    // construction yards a colony's own crews work as when it has less
	HabitatCapacity  = 1e6    // people housed per habitat module
	WorkforceShare   = 0.4    // share of population that works
	FoodPerPerson    = 5e-4   // t per person per day
	GoodsPerPerson   = 1e-3   // t of consumer goods per person per day
	settlementPerHab = 2e8    // people a settlement supports per habitability point
)

// MineOutput returns what a mine extracts of resource r at access 1, t per
// day: bulk resources at an industrial scale, fissiles and helium-3 a
// thousandth of that.
func MineOutput(r Resource) float64 {
	if r == Fissiles || r == Helium3 {
		return 1000
	}
	return 1e6
}

var rawProducts = []Resource{Metals, Silicates, Volatiles, RareElements, Fissiles, Helium3}

// Facilities is the facility table, indexed by FacilityType.
var Facilities = [NumFacilityTypes]FacilityInfo{
	Farm: {Name: "farm", Workers: 1e6, Power: 10, Work: 365, Category: CatIndustry,
		Cost: []Amount{{Silicates, 750e3}, {Alloys, 100e3}, {Components, 200e3}}, Products: []Resource{Food},
		Recipes: map[Resource]Recipe{Food: {Output: 4000}}},
	NuclearPlant: {Name: "nuclear plant", Workers: 1e6, Output: PowerOutput, Work: 1460, Category: CatIndustry,
		Cost: []Amount{{Silicates, 2.5e6}, {Alloys, 500e3}, {Components, 400e3}, {Electronics, 100e3}}},
	Mine: {Name: "mine", Workers: 1e6, Power: 20, Work: 1095, Category: CatIndustry,
		Cost: []Amount{{Silicates, 1.75e6}, {Alloys, 500e3}, {Components, 200e3}}, Products: rawProducts},
	Refinery: {Name: "refinery", Workers: 1e6, Power: 100, Work: 1095, Category: CatIndustry,
		Cost: []Amount{{Silicates, 3.75e6}, {Alloys, 1e6}, {Components, 500e3}}, Products: []Resource{Alloys, Propellant},
		Recipes: map[Resource]Recipe{
			Alloys:     {Inputs: []Amount{{Metals, 1e6}}, Output: 500e3},
			Propellant: {Inputs: []Amount{{Volatiles, 1e6}}, Output: 500e3},
		}},
	Factory: {Name: "factory", Workers: 1e6, Power: 80, Work: 730, Category: CatIndustry,
		Cost:     []Amount{{Silicates, 5e6}, {Alloys, 1e6}, {Components, 1e6}, {Electronics, 50e3}},
		Products: []Resource{Components, Electronics, ConsumerGoods},
		Recipes: map[Resource]Recipe{
			Components:    {Inputs: []Amount{{Metals, 400e3}, {Silicates, 400e3}, {RareElements, 10e3}}, Output: 400e3},
			Electronics:   {Inputs: []Amount{{Silicates, 200e3}, {RareElements, 20e3}}, Output: 100e3},
			ConsumerGoods: {Inputs: []Amount{{Components, 10e3}}, Output: 40e3},
		}},
	ConstructionYard: {Name: "construction yard", Workers: 1e6, Power: 50, Work: 730, Category: CatIndustry,
		Cost: []Amount{{Silicates, 3.75e6}, {Alloys, 1e6}, {Components, 500e3}}},
	ResearchLab: {Name: "research lab", Workers: 1e6, Power: 50, Work: 730, Category: CatResearch,
		Cost: []Amount{{Silicates, 1.75e6}, {Components, 500e3}, {Electronics, 200e3}}},
	School: {Name: "school", Workers: 1e6, Power: 10, Work: 545, Category: CatResearch,
		Cost: []Amount{{Silicates, 500e3}, {Components, 200e3}}},
	HabitatModule: {Name: "habitat module", Workers: 1e5, Power: 20, Work: 730, Housing: HabitatCapacity, Category: CatHousing,
		Cost: []Amount{{Silicates, 6.25e6}, {Alloys, 2e6}, {Components, 500e3}}},
	Shipyard: {Name: "shipyard", Workers: 1e6, Power: 100, Work: 1460, Category: CatIndustry,
		Cost: []Amount{{Silicates, 7.5e6}, {Alloys, 2e6}, {Components, 1e6}}},
	Spaceport: {Name: "spaceport", Workers: 1e6, Power: 50, Work: 1095, Category: CatIndustry,
		Cost: []Amount{{Silicates, 7.5e6}, {Alloys, 2e6}, {Components, 1e6}}},
	Defense: {Name: "defense", Workers: 1e6, Power: 50, Work: 730, Category: CatMilitary,
		Cost: []Amount{{Silicates, 7.5e6}, {Alloys, 2e6}, {Components, 1e6}}},
	AdminCenter: {Name: "administrative center", Workers: 1e6, Power: 20, Work: 730, Category: CatIndustry,
		Cost: []Amount{{Silicates, 5e6}, {Alloys, 1e6}, {Components, 1e6}}},
	RelayStation: {Name: "relay station", Workers: 1e3, Power: 5, Work: 180, Category: CatResearch,
		Cost: []Amount{{Silicates, 25e3}, {Components, 5e3}, {Electronics, 5e3}}},
	Terraformer: {Name: "terraformer", Workers: 1e5, Power: 200, Work: 1460, Category: CatIndustry,
		Cost: []Amount{{Silicates, 7.5e6}, {Alloys, 2e6}, {Components, 1e6}}},
	SolarPlant: {Name: "solar plant", Workers: 1e6, Output: PowerOutput, Work: 730, Category: CatIndustry,
		Cost: []Amount{{Silicates, 5e6}, {Alloys, 500e3}, {Components, 500e3}, {Electronics, 500e3}}},
	SailLaser: {Name: "laser sail station", Workers: 1e5, Power: 500, Work: 1095, Category: CatIndustry,
		Cost: []Amount{{Silicates, 5e6}, {Alloys, 1e6}, {Components, 1e6}, {Electronics, 200e3}}},
	// Needs no staff, but more power and electronics than a mine.
	AutomatedMine: {Name: "automated mine", Power: 100, Work: 1095, Category: CatIndustry,
		Cost: []Amount{{Silicates, 1.75e6}, {Alloys, 500e3}, {Components, 400e3}, {Electronics, 100e3}}, Products: rawProducts},
	InflatableHabitat: {Name: "inflatable habitat", Workers: 1e5, Power: 20, Work: 365, Housing: HabitatCapacity, Category: CatHousing,
		Cost: []Amount{{Silicates, 500e3}, {Alloys, 500e3}, {Components, 500e3}}},
	HollowAsteroid: {Name: "hollow asteroid habitat", Workers: 1e5, Power: 20, Work: 730, Housing: HabitatCapacity, Category: CatHousing,
		Excavate: 20e6},
	Arcology: {Name: "arcology", Workers: 5e5, Power: 150, Work: 2920, Housing: 10 * HabitatCapacity, Category: CatHousing,
		Cost: []Amount{{Silicates, 40e6}, {Alloys, 12e6}, {Components, 4e6}, {Electronics, 500e3}}},
	// Its own mirrors power it, and its farms feed as many as it houses.
	ONeillCylinder: {Name: "O'Neill cylinder", Workers: 6e6, Work: 7300, Housing: 50 * HabitatCapacity, Category: CatHousing,
		Cost: []Amount{{Silicates, 250e6}, {Alloys, 60e6}, {Components, 20e6}, {Electronics, 2e6}}, Products: []Resource{Food},
		Recipes: map[Resource]Recipe{Food: {Output: 50 * HabitatCapacity * FoodPerPerson}}},
	// Brews food in closed vats at about 10 kWh/kg, as gas fermentation does.
	FermentationPlant: {Name: "fermentation plant", Workers: 1e5, Power: 1600, Work: 730, Category: CatIndustry,
		Cost: []Amount{{Silicates, 500e3}, {Alloys, 300e3}, {Components, 300e3}, {Electronics, 20e3}}, Products: []Resource{Food},
		Recipes: map[Resource]Recipe{Food: {Inputs: []Amount{{Volatiles, 8000}}, Output: 4000}}},
	LaserBattery: {Name: "planetary laser battery", Workers: 1e6, Power: 500, Work: 1095, Category: CatMilitary,
		Cost: []Amount{{Silicates, 7.5e6}, {Alloys, 2e6}, {Components, 2e6}, {Electronics, 1e6}}},
	OrbitalFortress: {Name: "orbital fortress", Workers: 5e6, Power: 500, Work: 3650, Category: CatMilitary,
		Cost: []Amount{{Alloys, 30e6}, {Components, 10e6}, {Electronics, 2e6}}},
	Minefield: {Name: "minefield", Work: 180, Category: CatMilitary,
		Cost: []Amount{{Alloys, 500e3}, {Components, 500e3}, {Electronics, 200e3}}},
	RenewablePlant: {Name: "renewable plant", Workers: 1e6, Output: PowerOutput, Work: 1460, Category: CatIndustry,
		Cost: []Amount{{Silicates, 7.5e6}, {Alloys, 2e6}, {Components, 1e6}}},
	// Like a farm, but enclosed: lights and climate control use 5 times its power.
	SelfContainedFarm: {Name: "self-contained farm", Workers: 1e6, Power: 50, Work: 365, Category: CatIndustry,
		Cost: []Amount{{Silicates, 750e3}, {Alloys, 100e3}, {Components, 200e3}}, Products: []Resource{Food},
		Recipes: map[Resource]Recipe{Food: {Output: 4000}}},
}

// CompactScale is how many compact facilities make one full one. A compact
// habitat houses 10 000 people: a colony module's 8 000 colonists, the crew and some growth.
const CompactScale = 100

// compactOf lists the compact facility types and the full types they scale
// down.
var compactOf = [...][2]FacilityType{
	{CompactHabitat, HabitatModule},
	{CompactFarm, Farm},
	{CompactNuclearPlant, NuclearPlant},
	{CompactRelay, RelayStation},
}

// Compact facilities take workers, power, output, cost and build work at
// 1/CompactScale of the full type.
func init() {
	for _, c := range compactOf {
		f := Facilities[c[1]]
		k := 1.0 / CompactScale
		f.Name = "compact " + f.Name
		f.Workers /= CompactScale
		f.Power *= k
		f.Output *= k
		f.Work *= k
		f.Housing *= k
		f.Cost = scaleAmounts(f.Cost, k)
		if f.Recipes != nil {
			rs := map[Resource]Recipe{}
			for p, r := range f.Recipes {
				rs[p] = Recipe{Inputs: scaleAmounts(r.Inputs, k), Output: r.Output * k}
			}
			f.Recipes = rs
		}
		f.KitOnly = true
		Facilities[c[0]] = f
	}
	initColonyModule()
}

// scaleAmounts returns a copy of as with every amount times k.
func scaleAmounts(as []Amount, k float64) []Amount {
	out := make([]Amount, len(as))
	for i, a := range as {
		out[i] = Amount{a.Resource, a.Tonnes * k}
	}
	return out
}

// IsMine reports whether f extracts its product from the body's deposits.
func (f FacilityType) IsMine() bool { return f == Mine || f == AutomatedMine }

// IsPower reports whether f is a power plant.
func (f FacilityType) IsPower() bool { return Facilities[f].Output > 0 }

// powerPlants are the power plant types, in the order automation prefers
// them: free fuel first.
var powerPlants = []FacilityType{RenewablePlant, SolarPlant, NuclearPlant}

func (f FacilityType) String() string { return Facilities[f].Name }

// Mass returns the cargo mass of one dismantled facility: its build cost, t.
func (f FacilityType) Mass() float64 {
	m := 0.0
	for _, a := range Facilities[f].Cost {
		m += a.Tonnes
	}
	return m
}

// validProduct reports whether p is an allowed product of f. A facility
// without products takes product 0 and ignores it.
func (f FacilityType) validProduct(p Resource) bool {
	ps := Facilities[f].Products
	if len(ps) == 0 {
		return p == 0
	}
	for _, q := range ps {
		if q == p {
			return true
		}
	}
	return false
}
