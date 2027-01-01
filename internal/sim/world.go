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
	Dropped  [][]Part    // parts of deleted designs, not to be suggested again
	Ships    []Ship      // sorted by ID
	NextShip ShipID      // last ship ID given out
	Surveys  []Survey    // the player's knowledge, indexed by BodyID

	SurveyAuto ShipAutomation

	Polities       []Polity // computer polities; ID is index+1
	Fleets         []Fleet  // alien fleets
	Battles        []Battle // going on now
	DefenseAuto    ShipAutomation
	TowingAuto     ShipAutomation // tugs fetching comets
	Resettlement   ShipAutomation
	TradeAuto      ShipAutomation // freighters
	DesignAuto     AutoMode       // ship class design automation
	PoliticsAuto   AutoMode       // answers to demands for independence, offers to return and offers of peace
	Central        Government
	Risen          [NumFactions]bool // factions that came up after the start, see FactionRisen
	Policies       [NumPolicies]bool
	Disasters      Disasters  // difficulty: how often accidents and disasters strike
	Unrest         Difficulty // difficulty: how hard bad conditions hit stability
	Aliens         Difficulty // difficulty: how warlike alien polities are
	Seceded        int        // colonies lost to secession
	PeakPopulation int64
	Lost           *Summary // set when the game is lost

	rngSrc *rand.PCG // the running simulation's random source; see rand()
	rng    *rand.Rand
	places []place // by body: its position at the last time it was asked for as it is now

	Events         []Event
	AutoPause      map[EventKind]bool // per-kind overrides of the default auto-pause
	PauseRequested bool               // an event asks the client to pause; the client clears it
}

// Tick advances the world by one tick (one game hour). Daily and monthly
// steps run when the new time starts a day or month.
func (w *World) Tick() {
	w.Time += Hour
	w.moveShips()
	w.scrapArrived()
	w.doArrived()
	w.combatStep()
	if w.Time.IsDayStart() {
		for i := range w.Colonies {
			c := &w.Colonies[i]
			if w.alienRun(c) {
				continue
			}
			w.checkLifeSupport(c)
			w.terraformWork(c)
			w.build(c)
			w.goodsStep(c)
		}
		w.exchangeGoods()
		for i := range w.Colonies {
			if c := &w.Colonies[i]; !w.alienRun(c) {
				w.automate(c)
			}
		}
		w.researchStep()
		w.shipsBuild()
		w.supplyShips()
		w.cloneStep()
		w.surveyStep()
		w.surveyAutomation()
		w.groundStep()
		w.defenseAutomation()
		w.towingAutomation()
		w.resettlement(false)
		w.tradeAutomation(false)
		w.colonization(ColonizeSystem)
		w.refuelIdle()
		w.colonization(ColonizeAnywhere) // on full tanks, if there is helium-3 in the system
		w.terraformStep()
		w.dropRetired()
	}
	if w.Time.IsMonthStart() {
		for i := range w.Colonies {
			c := &w.Colonies[i]
			if w.alienRun(c) {
				continue // see growAliens
			}
			w.moveWorkers(c)
			w.grow(c)
			if c.Owner == 0 {
				w.decay(c)
			}
		}
		w.migrate()
		w.automateResearch()
		w.observe()
		w.studyStep()
		w.contactStep()
		w.civStep()
		w.warStep()
		w.designAutomation()
		w.catastropheStep()
		w.knowledgeDecay()
		w.civilWarRisk()
		w.coupStep()
		w.stabilityStep()
		w.loyaltyStep()
		w.independenceStep()
		w.checkLoss()
	}
	w.updateContact()
	if w.Time.IsMonthStart() {
		w.secessionStep()
	}
}

// BodyPosition returns the position of body id at time t in the system
// frame, in m. Moons add their parent's position.
func (w *World) BodyPosition(id BodyID, t Time) (x, y float64) {
	if t != w.Time {
		return w.bodyPosition(id, t)
	}
	if len(w.places) < len(w.Bodies) {
		w.places = append(w.places, make([]place, len(w.Bodies)-len(w.places))...)
	}
	p := &w.places[id]
	if !p.known || p.t != t {
		x, y := w.bodyPosition(id, t)
		*p = place{true, t, x, y}
	}
	return p.x, p.y
}

// place is where a body is at time t. Finding it takes solving Kepler's equation,
// and automation asks for the same few bodies over and over.
type place struct {
	known bool
	t     Time
	x, y  float64 // m
}

func (w *World) bodyPosition(id BodyID, t Time) (x, y float64) {
	b := &w.Bodies[id]
	x, y = b.Orbit.Position(t)
	if b.Parent != NoBody {
		px, py := w.BodyPosition(b.Parent, t)
		x, y = x+px, y+py
	}
	return x, y
}
