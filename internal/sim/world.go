// Package sim holds the game world and its rules. It must not import Ebitengine.
package sim

import "math/rand/v2"

// World is the whole game state.
type World struct {
	Seed      uint64    // seed for all generation
	Abundance Abundance // life.abundance, for systems generated later
	Era       Era       // galaxy.age and galaxy.metallicity, for systems generated later
	Empire    string    // display name of the player's empire
	Time      Time
	Systems   []System // index is SystemID; empty in single-system test worlds
	Bodies    []Body   // index is BodyID
	Home      BodyID   // the player's home world
	Colonies  []Colony // index is ColonyID

	Research Research

	Classes  []ShipClass // the player's ship designs
	Ships    []Ship      // sorted by ID
	NextShip ShipID      // last ship ID given out
	Surveys  []Survey    // the player's knowledge, indexed by BodyID

	Logistics  Logistics
	SurveyAuto ShipAutomation
	Orders     []Order // orders travelling at light speed, oldest first

	// YardDays is set when construction and ship queue progress counts
	// yard-days; older saves counted work points.
	YardDays bool
	// PowerTypes is set when power plants come in kinds (solar, renewable,
	// nuclear) and ships need power; older saves are migrated once.
	PowerTypes bool
	// CompactKits is set when colony modules carry compact facilities and
	// colony ships carry bulk tanks; older saves get the new starting
	// colony ships once.
	CompactKits bool
	// ModuleFounding is set when only colony modules found colonies and
	// carry 8 000 colonists; older saves had outposts, automated sites and
	// 10 000 colonists per module.
	ModuleFounding bool
	// RelayNeed is set when a colony's relays serve a limited population;
	// colonies of older saves get the relay stations they now need.
	RelayNeed bool
	// AwakePassengers is set when colonists and passengers use supplies on
	// ships; ships of older saves keep theirs asleep.
	AwakePassengers bool
	// EnclosedFarms is set when farms need habitability above 0. Farms in
	// older saves that lack it become self-contained on loading.
	EnclosedFarms bool

	Politics       Politics
	Polities       []Polity // computer polities; ID is index+1
	Fleets         []Fleet  // alien fleets
	DefenseAuto    ShipAutomation
	Resettlement   ShipAutomation
	DesignAuto     AutoMode // ship class design automation
	Policies       [NumPolicies]bool
	Disasters      Disasters  // difficulty: how often accidents and disasters strike
	Unrest         Difficulty // difficulty: how hard bad conditions hit stability
	Aliens         Difficulty // difficulty: how warlike alien polities are
	Seceded        int        // colonies lost to secession
	PeakPopulation int64
	Lost           *Summary // set when the game is lost

	rngSrc *rand.PCG // the running simulation's random source; see rand()
	rng    *rand.Rand

	Events         []Event
	AutoPause      map[EventKind]bool // per-kind overrides of the default auto-pause
	PauseRequested bool               // an event asks the client to pause; the client clears it
}

// Tick advances the world by one tick (one game hour). Daily and monthly
// steps run when the new time starts a day or month.
func (w *World) Tick() {
	w.Time += Hour
	w.deliverOrders()
	w.moveShips()
	w.scrapArrived()
	w.combatStep()
	if w.Time.IsDayStart() {
		for i := range w.Colonies {
			c := &w.Colonies[i]
			w.produce(c)
			w.construct(c)
			w.buildShips(c)
			w.autoTargets(c)
		}
		for i := range w.Colonies {
			w.automate(&w.Colonies[i])
		}
		w.researchStep()
		w.supplyShips()
		w.cloneStep()
		w.surveyStep()
		w.logisticsStep()
		w.skimStep()
		w.surveyAutomation()
		w.groundStep()
		w.defenseAutomation()
		w.resettlement()
		w.terraformStep()
	}
	if w.Time.IsMonthStart() {
		for i := range w.Colonies {
			w.grow(&w.Colonies[i])
		}
		w.automateResearch()
		w.observe()
		w.studyStep()
		w.contactStep()
		w.civStep()
		w.warStep()
		w.designAutomation()
		w.catastropheStep()
		w.knowledgeDecay()
		w.politicsStep()
		w.checkLoss()
	}
}

// BodyPosition returns the position of body id at time t in the system
// frame, in m. Moons add their parent's position.
func (w *World) BodyPosition(id BodyID, t Time) (x, y float64) {
	b := &w.Bodies[id]
	x, y = b.Orbit.Position(t)
	if b.Parent != NoBody {
		px, py := w.BodyPosition(b.Parent, t)
		x, y = x+px, y+py
	}
	return x, y
}
