package sim

// AutoMode is how much a management area runs by itself.
type AutoMode uint8

const (
	Manual    AutoMode = iota // nothing happens without player orders
	Advised                   // the game proposes, the player confirms
	Automatic                 // the game acts under the policy

	numAutoModes
)

var autoModeNames = [...]string{"manual", "advised", "automatic"}

func (m AutoMode) String() string { return autoModeNames[m] }

// Automation is the automation setting of one management area.
type Automation struct {
	Mode     AutoMode
	Priority [NumCategories]float64 // policy weights, 0 or more
	Built    [NumCategories]int     // items the policy added so far, to share builds by weight
}

// DefaultConstruction is the construction automation of a new colony.
// TODO(M9): global defaults per area, overridden per colony (F9 screen).
func DefaultConstruction() Automation {
	return Automation{Mode: Automatic, Priority: [NumCategories]float64{CatIndustry: 3, CatHousing: 0, CatResearch: 1, CatMilitary: 1}}
}

// fullStaff is the staffed share above which a facility counts as fully
// staffed when automation decides to build more of it.
const fullStaff = 0.99

// minAutoQueue is the queue length up to which automation adds items even
// with fewer yards; with more, it keeps one item per yard.
const minAutoQueue = 2

// categoryFacility is what the policy builds for each category.
var categoryFacility = [NumCategories]BuildItem{
	CatIndustry: {Type: Factory, Product: ConsumerGoods},
	CatHousing:  {Type: HabitatModule},
	CatResearch: {Type: ResearchLab},
	CatMilitary: {Type: Defense},
}

// categoryItem returns what the policy builds for category k at colony c.
// Housing is the cheapest kind known there.
func (w *World) categoryItem(c *Colony, k Category) BuildItem {
	if k == CatHousing {
		for _, t := range []FacilityType{HollowAsteroid, InflatableHabitat} {
			if w.FacilityAvailable(t) && w.SuitsSite(c, t, 0) == nil {
				return BuildItem{Type: t}
			}
		}
	}
	return categoryFacility[k]
}

// automate runs the daily construction automation for colony c.
func (w *World) automate(c *Colony) {
	a := &c.Construction
	if a.Mode == Manual {
		return
	}
	it, cat, ok := w.chooseBuild(c)
	if a.Mode == Advised {
		c.Proposals = c.Proposals[:0]
		if ok {
			c.Proposals = append(c.Proposals, it)
		}
		return
	}
	if !ok || w.shipInstead(c, it) {
		return
	}
	c.Queue = append(c.Queue, it)
	if cat < NumCategories {
		a.Built[cat]++
	}
	w.event(EventAutoBuild, c.ID, true, "%s: queued %s", c.Name, ItemName(it.Type, it.Product))
}

// chooseBuild picks the next item to build: first fixes for food, power and
// shortages, then an administrative center outside the capital, then the policy category with the highest weight per item
// already built. cat is NumCategories for fixes.
func (w *World) chooseBuild(c *Colony) (it BuildItem, cat Category, ok bool) {
	if len(c.Queue) >= max(minAutoQueue, projects(w.constructionYards(c))) {
		return BuildItem{}, 0, false
	}
	queued := func(t FacilityType, p Resource) bool {
		for _, q := range c.Queue {
			if q.Type == t && q.Product == p {
				return true
			}
		}
		return false
	}
	fix := func(t FacilityType, p Resource) (BuildItem, Category, bool) {
		return BuildItem{Type: t, Product: p}, NumCategories, !queued(t, p)
	}

	// More farms or plants do not help while the ones there are not fully
	// staffed: they are short of workers, or held back by a full stock.
	busy := func(t FacilityType, p Resource) bool {
		for _, f := range c.Facilities {
			if f.Type == t && f.Product == p && f.Count > 0 && f.Staffed < fullStaff {
				return false
			}
		}
		return true
	}
	if need := float64(c.Population()) * FoodPerPerson; c.Produced[Food] < need*1.05 && busy(Farm, Food) {
		return fix(Farm, Food)
	}
	// More nuclear plants do not help while those there lack fuel: the
	// shortage below builds a fissiles mine instead.
	plantsBusy := busy(NuclearPlant, 0) && busy(SolarPlant, 0) && busy(RenewablePlant, 0)
	if p := w.bestPlant(c); c.PowerSupply < c.PowerDemand*1.05 && plantsBusy && !(p == NuclearPlant && c.Short[Fissiles]) {
		return fix(p, 0)
	}
	if t, ok := w.relayWanted(c); ok && !queued(t, 0) {
		return fix(t, 0)
	}
	free := w.freeWorkers(c)
	for _, q := range c.Queue {
		free -= float64(Facilities[q.Type].Workers) // workers the queue will need
	}
	if free < minFreeWorkers {
		// No workers for anything else, but automated mines need none.
		// Small colonies cannot use an industrial mine.
		if c.Population() >= minFreeWorkers && w.FacilityAvailable(AutomatedMine) {
			for r := range NumResources {
				if c.Short[r] && r.IsRaw() && w.Minable(c, r) && !queued(Mine, r) && !queued(AutomatedMine, r) {
					return fix(AutomatedMine, r)
				}
			}
		}
		return BuildItem{}, 0, false
	}
	for r := range NumResources {
		if !c.Short[r] {
			continue
		}
		switch {
		case r.IsRaw():
			if w.Minable(c, r) {
				return fix(Mine, r)
			}
		case r == Alloys || r == Propellant:
			return fix(Refinery, r)
		case r != Food:
			return fix(Factory, r)
		}
	}

	if w.wantsAdminCenter(c) {
		return fix(AdminCenter, 0)
	}

	a := &c.Construction
	prio := a.Priority
	best, bestScore := Category(0), 0.0
	for k := range NumCategories {
		if !w.FacilityAvailable(categoryFacility[k].Type) {
			continue
		}
		if s := prio[k] / float64(1+a.Built[k]); s > bestScore {
			best, bestScore = k, s
		}
	}
	if bestScore == 0 {
		return BuildItem{}, 0, false
	}
	it = w.categoryItem(c, best)
	if !w.FacilityAvailable(it.Type) {
		return BuildItem{}, 0, false
	}
	for _, in := range Facilities[it.Type].Recipes[it.Product].Inputs {
		if c.Short[in.Resource] {
			return BuildItem{}, 0, false // more consumers of a short input would not help
		}
	}
	return it, best, true
}
