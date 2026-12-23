package sim

import "slices"

// ColonyID identifies a colony. It is the colony's index in World.Colonies.
type ColonyID int32

// ColonyType is the kind of colony.
type ColonyType uint8

const (
	Settlement ColonyType = iota
	Habitat
	oldOutpost       // retired; saves are converted by migrateModuleFounding
	oldAutomatedSite // retired; saves are converted by migrateModuleFounding
)

var colonyTypeNames = [...]string{"settlement", "habitat", "outpost", "automated site"}

func (t ColonyType) String() string { return colonyTypeNames[t] }

// Facility is a group of identical facilities in a colony.
type Facility struct {
	Type    FacilityType
	Product Resource // what it makes or mines; 0 for facilities without a product
	Count   int      // whole facilities; only these work
	Parts   int      // hundredths of one more facility, 0 to 99; moved by freighters, does not work
	Staffed float64  // share of full staff at the last production step, 0 to 1
	Weight  float64  // staffing weight against the colony's other facilities, 0 or more
	Target  int      // whole facilities the colony wants; automated logistics moves those above it away and brings more up to it
}

// Needs of a pop, in the order they matter.
const (
	NeedFood = iota
	NeedShelter
	NeedSafety
	NeedGoods
	NumNeeds
)

// Pop is a group of people in one colony who share a species.
// TODO(M6): faction mix.
type Pop struct {
	Species string
	Size    int64             // people
	Needs   [NumNeeds]float64 // share of each need met last month, 0 to 1
	Growth  float64           // people born less died that do not yet make a whole person, -0.5 to 0.5
}

// BuildItem is an entry in a construction queue.
type BuildItem struct {
	Type     FacilityType
	Product  Resource
	Paid     bool    // goods were taken
	Progress float64 // construction points done
}

// Colony is anything the player builds on or around a body.
type Colony struct {
	ID         ColonyID
	Name       string
	Body       BodyID
	Type       ColonyType
	Facilities []Facility // sorted by type, then product
	Stock      Stockpile
	Pops       []Pop
	Queue      []BuildItem
	ShipQueue  []ShipOrder

	Owner        PolityID // 0 is the player
	Stability    float64  // 0 to 100
	Unrest       UnrestStage
	SecedeMonths int // months in a row in the secession stage

	Blockaded      bool    // an enemy fleet is in orbit; set daily
	Barren         bool    // the body has habitability 0, so farms are of no use; set daily
	DefenseDamage  float64 // points of damage taken by defense installations since the last one fell
	FortressDamage float64 // the same for orbital fortresses
	LaserDamage    float64 // and for planetary laser batteries
	GarrisonLoss   float64 // soldiers lost since the garrison last recovered

	Uprising *Uprising // machines at war with the people here, or nil
	Machines bool      // machines hold the colony and killed its people

	Construction     Automation
	StaffManual      bool                         // staffing weights are the player's; otherwise set daily (autoWeights)
	TargetManual     bool                         // facility targets are the player's; otherwise set daily (autoTargets)
	Migration        MigrationRole                // for automated resettlement
	Terraform        [NumTerraformOptions]float64 `json:"TerraformWeights"` // how its terraformers share out, by weight
	AtmTarget        float64                      // atm, target of the atmosphere option; 0 means DefaultAtmTarget
	OldTerraform     uint8                        `json:"Terraform,omitempty"` // the one option of saves before weights
	HideConstruction bool                         // F4 shows the construction weights collapsed; a display choice kept with the save
	HideTerraform    bool                         // F4 shows the terraforming weights collapsed; a display choice kept with the save
	HideBuild        bool                         // F4 shows the build buttons collapsed; a display choice kept with the save
	HideQueue        bool                         // F4 shows the queue collapsed; a display choice kept with the save
	Prosperity       float64                      // years of needs met; see demography.go
	Decadence        float64                      // 0 to 1; see demography.go
	FoodCutUntil     Time                         // a supervolcano halves farm output until then
	Proposals        []BuildItem                  // Advised mode: items proposed for the queue

	// Results of the last daily step, for display and automation.
	Produced                 Stockpile          // t made or mined
	Consumed                 Stockpile          // t used by facilities and people
	Spent                    Stockpile          // t of Consumed paid for construction and ships
	PowerSupply, PowerDemand float64            // MW
	ResearchPoints           float64            // research points made, before technology bonuses
	GoodsChange              float64            // change of consumer goods use per person by technologies and policies, a share
	Short                    [NumResources]bool // an input or need was short

	// Running totals over the current month, for population needs, t.
	FoodNeed, FoodGot, GoodsNeed, GoodsGot float64
	Milestone                              int64 // last population milestone reported, people
}

// Population returns the number of people in the colony.
func (c *Colony) Population() int64 {
	var n int64
	for _, p := range c.Pops {
		n += p.Size
	}
	return n
}

// Count returns how many facilities of type t with product p the colony has.
func (c *Colony) Count(t FacilityType, p Resource) int {
	if i, ok := c.findFacility(t, p); ok {
		return c.Facilities[i].Count
	}
	return 0
}

func (c *Colony) findFacility(t FacilityType, p Resource) (int, bool) {
	return slices.BinarySearchFunc(c.Facilities, Facility{Type: t, Product: p}, func(a, b Facility) int {
		if a.Type != b.Type {
			return int(a.Type) - int(b.Type)
		}
		return int(a.Product) - int(b.Product)
	})
}

// addFacilities adds n facilities, keeping the slice sorted.
func (c *Colony) addFacilities(t FacilityType, p Resource, n int) {
	i, ok := c.findFacility(t, p)
	if !ok {
		c.Facilities = slices.Insert(c.Facilities, i, Facility{Type: t, Product: p, Weight: DefaultWeight})
	}
	c.Facilities[i].Count += n
}

// Amount returns the facilities in f, counting the partial one.
func (f Facility) Amount() float64 { return float64(f.Count) + float64(f.Parts)/100 }

// addParts adds n hundredths of a facility (negative removes), keeping the
// slice sorted. Whole facilities form from the hundredths.
func (c *Colony) addParts(t FacilityType, p Resource, n int) {
	i, ok := c.findFacility(t, p)
	if !ok {
		c.Facilities = slices.Insert(c.Facilities, i, Facility{Type: t, Product: p, Weight: DefaultWeight})
	}
	f := &c.Facilities[i]
	h := f.Count*100 + f.Parts + n
	f.Count, f.Parts = h/100, h%100
}

// capacity returns how many people the colony houses.
func (c *Colony) capacity(w *World) float64 {
	n := 0.0
	for _, f := range c.Facilities {
		n += Facilities[f.Type].Housing * float64(f.Count)
	}
	if c.Type == Settlement {
		n += float64(w.Bodies[c.Body].Habitability) * settlementPerHab * w.Modifier(ModOutdoors)
	}
	return n
}

// Starting values for the home colony.
const (
	homePopulation = 8e9 // people
	homeStockDays  = 60  // days of food and consumer goods in stock at the start
)

// homeFacilities is the starting facility set of the home colony.
var homeFacilities = []Facility{
	{Type: Farm, Product: Food, Count: 1100},
	{Type: NuclearPlant, Count: 20},
	{Type: RenewablePlant, Count: 20},
	{Type: SolarPlant, Count: 10},
	{Type: Mine, Product: Metals, Count: 40},
	{Type: Mine, Product: Silicates, Count: 30},
	{Type: Mine, Product: Volatiles, Count: 5},
	{Type: Mine, Product: RareElements, Count: 1},
	{Type: Mine, Product: Fissiles, Count: 1},
	{Type: Refinery, Product: Alloys, Count: 10},
	{Type: Factory, Product: Components, Count: 60},
	{Type: Factory, Product: Electronics, Count: 10},
	{Type: Factory, Product: ConsumerGoods, Count: 200},
	{Type: ConstructionYard, Count: 50},
	{Type: ResearchLab, Count: 100},
	{Type: School, Count: 100},
	{Type: Shipyard, Count: 1},
	{Type: Spaceport, Count: 1},
	{Type: AdminCenter, Count: 1},
}

// FoundHomeColony creates the home colony on body w.Home with the starting
// population, facilities and stock.
func (w *World) FoundHomeColony() ColonyID {
	w.YardDays = true
	w.PowerTypes = true
	w.CompactKits, w.ModuleFounding, w.RelayNeed, w.AwakePassengers, w.EnclosedFarms = true, true, true, true, true
	c := Colony{
		ID:           ColonyID(len(w.Colonies)),
		Name:         w.Bodies[w.Home].Name,
		Body:         w.Home,
		Type:         Settlement,
		Pops:         []Pop{{Species: "human", Size: homePopulation, Needs: [NumNeeds]float64{1, 1, 1, 1}}},
		Construction: DefaultConstruction(),
		Milestone:    milestoneBelow(homePopulation),
	}
	for _, f := range homeFacilities {
		c.addFacilities(f.Type, f.Product, f.Count)
	}
	// Where sun or weather is poor, the home world runs on nuclear power instead.
	for _, t := range []FacilityType{SolarPlant, RenewablePlant} {
		if n := c.Count(t, 0); w.PlantOutput(t, w.Home) < 0.5*PowerOutput {
			c.removeFacilities(t, n)
			c.addFacilities(NuclearPlant, 0, n)
		}
	}
	c.Stock.Add(Food, homePopulation*FoodPerPerson*homeStockDays)
	c.Stock.Add(ConsumerGoods, homePopulation*GoodsPerPerson*homeStockDays)
	c.Stock.Add(Fissiles, float64(c.Count(NuclearPlant, 0))*FissionFuel*homeStockDays)
	c.Stock.Add(Silicates, 50e6)
	c.Stock.Add(Alloys, 50e6)
	c.Stock.Add(Components, 50e6)
	c.Stock.Add(Electronics, 5e6)
	c.Stock.Add(Propellant, 20e6)
	w.Colonies = append(w.Colonies, c)
	w.grantStartingTechs()
	w.Classes = StartingClasses()
	w.startSurveys()
	w.Logistics = DefaultLogistics()
	w.SurveyAuto.Mode = Automatic
	w.DefenseAuto.Mode = Automatic
	w.Resettlement.Mode = Automatic
	w.DesignAuto = Advised
	w.Colonies[c.ID].Stability = 70
	w.startPolitics()
	w.Politics.Auto.Mode = Automatic
	return c.ID
}

// Thresholds and values the economy screen shows.
const (
	HardshipNeeds   = hardshipNeeds   // a need met below this share is hardship
	ProsperousNeeds = prosperousNeeds // every need met at least this much is prosperity
	MinFreeWorkers  = minFreeWorkers  // people; fewer free workers stop automatic growth
)

// PowerMet returns the share of colony c's power demand that its supply
// covered at the last production step, 0 to 1.
func (c *Colony) PowerMet() float64 { return c.powerFactor() }

// Housing returns how many people colony c houses.
func (w *World) Housing(c *Colony) float64 { return c.capacity(w) }

// FreeWorkers returns the workers of colony c that its facilities did not
// take at the last production step.
func (w *World) FreeWorkers(c *Colony) float64 { return w.freeWorkers(c) }
