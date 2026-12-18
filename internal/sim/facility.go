package sim

// FacilityType is a kind of facility. The order is the staffing priority:
// when workers are short, earlier types are staffed first. It is also the
// production order, so mines run before the refineries and factories that
// use their output.
type FacilityType uint8

const (
	Farm FacilityType = iota
	PowerPlant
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
	Power    float64    // MW used; power plants produce PowerOutput instead
	Cost     []Amount   // goods taken when construction starts
	Work     float64    // construction points to build
	Category Category   // for the automation policy
	Products []Resource // allowed products; empty for facilities without one
	// Recipes by product, for facilities that make goods. Mines have no
	// recipe: they take MineOutput / access from the body's deposit.
	Recipes map[Resource]Recipe
}

const (
	MineOutput       = 1000.0 // t per day per mine at access 1
	PowerOutput      = 1000.0 // MW per power plant
	YardCapacity     = 100.0  // construction points per day per yard
	BaseConstruction = 10.0   // construction points per day any colony makes without a yard
	HabitatCapacity  = 1e6    // people housed per habitat module
	WorkforceShare   = 0.4    // share of population that works
	FoodPerPerson    = 5e-4   // t per person per day
	GoodsPerPerson   = 1e-5   // t of consumer goods per person per day
	settlementPerHab = 2e8    // people a settlement supports per habitability point
)

var rawProducts = []Resource{Metals, Silicates, Volatiles, RareElements, Fissiles, Helium3}

// Facilities is the facility table, indexed by FacilityType.
var Facilities = [NumFacilityTypes]FacilityInfo{
	Farm: {Name: "farm", Workers: 1e6, Power: 10, Work: 2000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 100}, {Components, 200}}, Products: []Resource{Food},
		Recipes: map[Resource]Recipe{Food: {Output: 4000}}},
	PowerPlant: {Name: "power plant", Workers: 1e6, Work: 4000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 1000}, {Components, 500}}},
	Mine: {Name: "mine", Workers: 1e6, Power: 20, Work: 3000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 500}, {Components, 200}}, Products: rawProducts},
	Refinery: {Name: "refinery", Workers: 1e6, Power: 100, Work: 4000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 1000}, {Components, 500}}, Products: []Resource{Alloys, Propellant},
		Recipes: map[Resource]Recipe{
			Alloys:     {Inputs: []Amount{{Metals, 1000}}, Output: 500},
			Propellant: {Inputs: []Amount{{Volatiles, 1000}}, Output: 500},
		}},
	Factory: {Name: "factory", Workers: 1e6, Power: 80, Work: 5000, Category: CatIndustry,
		Cost:     []Amount{{Alloys, 1000}, {Components, 1000}, {Electronics, 50}},
		Products: []Resource{Components, Electronics, ConsumerGoods},
		Recipes: map[Resource]Recipe{
			Components:    {Inputs: []Amount{{Metals, 400}, {Silicates, 400}, {RareElements, 10}}, Output: 400},
			Electronics:   {Inputs: []Amount{{Silicates, 200}, {RareElements, 20}}, Output: 100},
			ConsumerGoods: {Inputs: []Amount{{Components, 100}}, Output: 400},
		}},
	ConstructionYard: {Name: "construction yard", Workers: 1e6, Power: 50, Work: 4000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 1000}, {Components, 500}}},
	ResearchLab: {Name: "research lab", Workers: 1e6, Power: 50, Work: 5000, Category: CatResearch,
		Cost: []Amount{{Components, 500}, {Electronics, 200}}},
	School: {Name: "school", Workers: 1e6, Power: 10, Work: 2000, Category: CatResearch,
		Cost: []Amount{{Components, 200}}},
	HabitatModule: {Name: "habitat module", Workers: 1e5, Power: 20, Work: 6000, Category: CatHousing,
		Cost: []Amount{{Alloys, 2000}, {Components, 500}}},
	Shipyard: {Name: "shipyard", Workers: 1e6, Power: 100, Work: 8000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 2000}, {Components, 1000}}},
	Spaceport: {Name: "spaceport", Workers: 1e6, Power: 50, Work: 6000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 2000}, {Components, 1000}}},
	Defense: {Name: "defense", Workers: 1e6, Power: 50, Work: 6000, Category: CatMilitary,
		Cost: []Amount{{Alloys, 2000}, {Components, 1000}}},
	AdminCenter: {Name: "administrative center", Workers: 1e6, Power: 20, Work: 6000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 1000}, {Components, 1000}}},
	RelayStation: {Name: "relay station", Workers: 1e3, Power: 5, Work: 500, Category: CatResearch,
		Cost: []Amount{{Components, 50}, {Electronics, 50}}},
	Terraformer: {Name: "terraformer", Workers: 1e5, Power: 200, Work: 6000, Category: CatIndustry,
		Cost: []Amount{{Alloys, 2000}, {Components, 1000}}},
}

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
