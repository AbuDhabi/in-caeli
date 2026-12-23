package sim

import (
	"fmt"
	"math"
)

// NoTech marks a component available from the start.
const NoTech TechID = -1

// ComponentType identifies a ship component. It is the index in ShipComponents.
type ComponentType uint8

const (
	CompHull ComponentType = iota
	CompThermalRocket
	CompFusionDrive
	CompTank
	CompSupplies
	CompQuarters
	CompAutomationCore
	CompSurveySensors
	CompSurveyTelescope
	CompCargo
	CompColonyModule
	CompRelay
	CompWarpDrive
	CompWarpTank
	CompInterceptors
	CompCoilgun
	CompLaser
	CompShapedCharge
	CompArmor
	CompWhipple
	CompTroopBay
	CompPassengerCabin
	CompTowRig
	CompSkimmer
	CompRefinery
	CompSolarArray
	CompFissionReactor
	CompFusionReactor
	CompTunedWarpDrive
	CompShapedWarpDrive
	CompLatticeWarpDrive
	CompPointDefense
	CompRailgun
	CompReactiveArmor
	CompHeatSinkArmor
	CompParticleBeam
	CompBoronNitrideArmor
	CompXRayLaser
	CompMagneticShield
	CompKillVehicle
	CompBulkTank
	CompLaserSail
	CompPulsedFusionDrive
	CompAntimatterDrive
	CompConstructionModule
	CompSelfHealingHull
	CompCryoBerths
	CompCryoColonyModule
	CompECM
	CompVonNeumann
	CompDroneSwarm

	NumComponents
)

// Component is a part of a ship. See docs/design/ships.md.
type Component struct {
	Name            string
	Tech            TechID   // unlocking technology, or NoTech
	Mass            float64  // kg, dry
	Cost            []Amount // goods to build one
	Crew            int      // people needed to run it
	Berths          int      // people it houses
	Thrust          float64  // N
	ExhaustVelocity float64  // m/s
	Propellant      float64  // kg of propellant it holds
	Supplies        float64  // crew-days of supplies it holds
	Automation      bool     // the ship needs no crew
	Survey          float64  // survey points per day
	Cargo           float64  // kg of goods it holds
	Colonists       int64    // people it carries to a new colony
	Passengers      int64    // people it carries between colonies; cannot found one
	Cryo            bool     // its colonists or passengers sleep and use no supplies
	Relay           bool     // FTL communication
	Sail            bool     // laser sail stations push the ship
	WarpSpeed       float64  // ly/day
	WarpFuel        float64  // t of helium-3 it holds
	Attack          float64  // firepower points; see docs/design/ships.md#conflict
	HP              float64  // damage it absorbs, points
	Jamming         float64  // share of enemy fleets' damage it stops at the body it orbits
	Troops          float64  // soldiers it carries
	Tow             bool     // can take another ship in tow
	Skim            float64  // t/day of helium-3 it scoops from a giant at access 1
	Refine          float64  // t/day of propellant it makes from a giant's volatiles at access 1
	Power           float64  // W it uses while working
	Reactor         float64  // W a reactor makes anywhere
	Solar           float64  // W a solar array makes in Earth's starlight (1 AU from the Sun)
	Yards           float64  // construction yards it works as at a colony it orbits
	Repair          float64  // share of the ship's hit points it restores per day
	Replicate       float64  // shipyards it works as when the ship copies itself
	SelfCarried     bool     // has its own structure, so it needs no hull frames
	Work            float64  // shipyard-days to build one; 0 means Mass at ShipDaysPerTonne
}

// IsDrive reports whether c is a drive.
func (c *Component) IsDrive() bool { return c.Thrust > 0 }

const tonne = 1000 // kg

// ShipComponents is the component table, indexed by ComponentType. Ships fly
// straight lines, which is slower than real transfer orbits, so the starting
// drive is a nuclear thermal rocket (about 19 km/s with full tanks): about
// six months to Mars at a good alignment, as ships.md asks.
var ShipComponents = [NumComponents]Component{
	CompHull: {Name: "hull frame", Tech: NoTech, Mass: 20 * tonne, HP: 50,
		Cost: []Amount{{Alloys, 20}}},
	CompThermalRocket: {Name: "nuclear thermal rocket", Tech: NoTech, Mass: 10 * tonne, Crew: 2,
		Thrust: 3e5, ExhaustVelocity: 9000,
		Cost: []Amount{{Alloys, 10}, {Components, 5}, {Fissiles, 1}}},
	CompFusionDrive: {Name: "fusion drive", Tech: TechFusionDrive, Mass: 40 * tonne, Crew: 4,
		Thrust: 4e5, ExhaustVelocity: 2e5,
		Cost: []Amount{{Alloys, 40}, {Components, 20}, {Electronics, 5}}},
	CompTank: {Name: "propellant tank", Tech: NoTech, Mass: 2 * tonne, Propellant: 40 * tonne,
		Cost: []Amount{{Alloys, 4}}},
	CompSupplies: {Name: "supply store", Tech: NoTech, Mass: 2 * tonne, Supplies: 3000,
		Cost: []Amount{{Alloys, 2}, {Components, 1}}},
	CompQuarters: {Name: "crew quarters", Tech: NoTech, Mass: 10 * tonne, Power: 30e3, Berths: 10,
		Cost: []Amount{{Alloys, 10}, {Components, 2}, {ConsumerGoods, 1}}},
	CompAutomationCore: {Name: "autonomous probe core", Tech: TechAutonomousProbes, Mass: 1 * tonne, Power: 1e3, Automation: true,
		Cost: []Amount{{Electronics, 2}}},
	CompSurveySensors: {Name: "survey sensors", Tech: NoTech, Mass: 3 * tonne, Power: 10e3, Crew: 2, Survey: 1,
		Cost: []Amount{{Components, 1}, {Electronics, 2}}},
	CompSurveyTelescope: {Name: "survey telescope", Tech: TechSurveyTelescopes, Mass: 5 * tonne, Power: 20e3, Crew: 2, Survey: 3,
		Cost: []Amount{{Components, 2}, {Electronics, 4}}},
	CompCargo: {Name: "cargo bay", Tech: NoTech, Mass: 5 * tonne, Cargo: 200 * tonne,
		Cost: []Amount{{Alloys, 5}}},
	CompColonyModule: {Name: "colony module", Tech: NoTech, Mass: 100 * tonne, Power: 100e3, Crew: 2, Colonists: 8000, Supplies: 8000 * passengerDays, SelfCarried: true,
		Cost: []Amount{{Alloys, 100}, {Components, 50}, {ConsumerGoods, 50}}},
	CompRelay: {Name: "entanglement relay", Tech: TechEntanglementRelay, Mass: 2 * tonne, Power: 20e3, Relay: true,
		Cost: []Amount{{Electronics, 5}}},
	CompWarpDrive: {Name: "warp drive", Tech: TechWarpDrive, Mass: 60 * tonne, Crew: 4, WarpSpeed: 0.1,
		Cost: []Amount{{Alloys, 40}, {Components, 30}, {Electronics, 20}, {RareElements, 10}}},
	CompWarpTank: {Name: "warp fuel tank", Tech: TechWarpDrive, Mass: 2 * tonne, WarpFuel: 20,
		Cost: []Amount{{Alloys, 4}}},
	CompInterceptors: {Name: "kinetic interceptor", Tech: TechKineticInterceptors, Mass: 10 * tonne, Power: 20e3, Crew: 2, Attack: 10,
		Cost: []Amount{{Alloys, 8}, {Components, 4}, {Electronics, 2}}},
	CompCoilgun: {Name: "coilgun", Tech: TechCoilguns, Mass: 20 * tonne, Power: 500e3, Crew: 3, Attack: 25,
		Cost: []Amount{{Alloys, 15}, {Components, 8}, {Electronics, 4}}},
	CompLaser: {Name: "laser battery", Tech: TechLasers, Mass: 15 * tonne, Power: 1e6, Crew: 2, Attack: 30,
		Cost: []Amount{{Components, 10}, {Electronics, 10}}},
	CompShapedCharge: {Name: "nuclear shaped charge", Tech: TechShapedCharges, Mass: 10 * tonne, Power: 10e3, Crew: 2, Attack: 40,
		Cost: []Amount{{Alloys, 5}, {Components, 4}, {Fissiles, 2}}},
	CompArmor: {Name: "composite armor", Tech: TechCompositeArmor, Mass: 20 * tonne, HP: 100,
		Cost: []Amount{{Alloys, 20}}},
	CompWhipple: {Name: "Whipple shield", Tech: TechWhippleShielding, Mass: 5 * tonne, HP: 40,
		Cost: []Amount{{Alloys, 5}}},
	// 20 t of cabin and 730 t of supplies, which take no shipyard work.
	CompPassengerCabin: {Name: "passenger cabin", Tech: NoTech, Mass: (20 + 2000*passengerDays*FoodPerPerson) * tonne, Power: 20e3, Crew: 1,
		Passengers: 2000, Supplies: 2000 * passengerDays, SelfCarried: true, Work: 20 * ShipDaysPerTonne,
		Cost: []Amount{{Alloys, 15}, {Components, 5}, {ConsumerGoods, 5}}},
	CompTroopBay: {Name: "troop bay", Tech: TechMilitaryDoctrine, Mass: 20 * tonne, Power: 50e3, Crew: 1, Troops: 1000,
		Cost: []Amount{{Alloys, 15}, {Components, 5}, {ConsumerGoods, 2}}},
	CompTowRig: {Name: "tow rig", Tech: NoTech, Mass: 5 * tonne, Crew: 1, Tow: true,
		Cost: []Amount{{Alloys, 5}, {Components, 2}}},
	CompSkimmer: {Name: "helium-3 skimmer", Tech: TechGasGiantHarvesting, Mass: 15 * tonne, Power: 200e3, Crew: 2, Skim: 50,
		Cost: []Amount{{Alloys, 10}, {Components, 5}, {Electronics, 2}}},
	CompRefinery: {Name: "propellant refinery", Tech: TechGasGiantHarvesting, Mass: 15 * tonne, Power: 1e6, Crew: 2, Refine: 20,
		Cost: []Amount{{Alloys, 10}, {Components, 5}, {Electronics, 2}}},
	// Roll-out arrays of about 100 W/kg; output falls with the square of
	// the distance from the star.
	CompSolarArray: {Name: "solar array", Tech: NoTech, Mass: 1 * tonne, Solar: 100e3,
		Cost: []Amount{{Components, 0.5}, {Electronics, 0.5}}},
	// A space fission reactor with its radiators, about 50 W/kg; its core
	// load lasts the ship's life.
	CompFissionReactor: {Name: "fission reactor", Tech: NoTech, Mass: 4 * tonne, Reactor: 200e3,
		Cost: []Amount{{Alloys, 2}, {Components, 1}, {Fissiles, 1}}},
	CompFusionReactor: {Name: "fusion reactor", Tech: TechFusionReactor, Mass: 20 * tonne, Reactor: 5e6,
		Cost: []Amount{{Alloys, 10}, {Components, 5}, {Electronics, 3}}},
	// Warp drive upgrades from random Physics technologies. A class flies at
	// the speed of its fastest drive, so old designs must be redone.
	CompTunedWarpDrive: {Name: "tuned warp drive", Tech: TechTunedWarpCoils, Mass: 60 * tonne, Crew: 4, WarpSpeed: 0.15,
		Cost: []Amount{{Alloys, 40}, {Components, 35}, {Electronics, 25}, {RareElements, 12}}},
	CompShapedWarpDrive: {Name: "shaped-field warp drive", Tech: TechShapedFieldWarp, Mass: 60 * tonne, Crew: 4, WarpSpeed: 0.25,
		Cost: []Amount{{Alloys, 40}, {Components, 40}, {Electronics, 30}, {RareElements, 15}}},
	CompLatticeWarpDrive: {Name: "lattice warp drive", Tech: TechLatticeWarp, Mass: 70 * tonne, Crew: 4, WarpSpeed: 0.4,
		Cost: []Amount{{Alloys, 45}, {Components, 50}, {Electronics, 40}, {RareElements, 20}}},
	// Later weapons and armor from random Military technologies. Point
	// defense counts as armor: it stops hits rather than dealing them.
	CompPointDefense: {Name: "point defense laser", Tech: TechPointDefense, Mass: 8 * tonne, Power: 500e3, Crew: 1, HP: 60,
		Cost: []Amount{{Components, 6}, {Electronics, 6}}},
	CompRailgun: {Name: "railgun", Tech: TechRailguns, Mass: 25 * tonne, Power: 2e6, Crew: 3, Attack: 45,
		Cost: []Amount{{Alloys, 20}, {Components, 10}, {Electronics, 6}}},
	CompReactiveArmor: {Name: "reactive armor", Tech: TechReactiveArmor, Mass: 25 * tonne, HP: 150,
		Cost: []Amount{{Alloys, 25}, {Components, 3}}},
	CompHeatSinkArmor: {Name: "heat-sink armor", Tech: TechDropletRadiators, Mass: 10 * tonne, Power: 50e3, HP: 70,
		Cost: []Amount{{Alloys, 8}, {Components, 4}}},
	CompParticleBeam: {Name: "particle beam", Tech: TechParticleBeams, Mass: 30 * tonne, Power: 5e6, Crew: 3, Attack: 60,
		Cost: []Amount{{Components, 15}, {Electronics, 15}, {RareElements, 2}}},
	CompBoronNitrideArmor: {Name: "boron nitride armor", Tech: TechBoronNitrideArmor, Mass: 20 * tonne, HP: 200,
		Cost: []Amount{{Alloys, 15}, {Components, 5}, {RareElements, 3}}},
	CompXRayLaser: {Name: "X-ray laser warhead", Tech: TechXRayLasers, Mass: 12 * tonne, Power: 10e3, Crew: 2, Attack: 70,
		Cost: []Amount{{Alloys, 5}, {Components, 6}, {Electronics, 4}, {Fissiles, 4}}},
	CompMagneticShield: {Name: "magnetic shield", Tech: TechPlasmaMagnetospheres, Mass: 10 * tonne, Power: 2e6, Crew: 1, HP: 120,
		Cost: []Amount{{Components, 8}, {Electronics, 8}, {RareElements, 4}}},
	CompKillVehicle: {Name: "relativistic kill vehicle", Tech: TechRelativisticWeapons, Mass: 30 * tonne, Power: 20e3, Crew: 2, Attack: 120,
		Cost: []Amount{{Alloys, 15}, {Components, 15}, {Electronics, 10}, {RareElements, 8}}},
	// A plain welded tank for ships that carry a colony module's
	// hundred-thousand-tonne kit: quick to build for its size.
	CompBulkTank: {Name: "bulk propellant tank", Tech: NoTech, Mass: 100 * tonne, Propellant: 2000 * tonne, Work: 1, SelfCarried: true,
		Cost: []Amount{{Alloys, 200}}},
	CompLaserSail: {Name: "laser sail", Tech: TechLaserSails, Mass: 5 * tonne, Sail: true,
		Cost: []Amount{{Alloys, 2}, {Components, 3}, {Electronics, 1}}},
	// Later sublight drives from random Physics technologies.
	CompPulsedFusionDrive: {Name: "pulsed fusion drive", Tech: TechPulsedFusion, Mass: 60 * tonne, Crew: 4,
		Thrust: 1e6, ExhaustVelocity: 4e5,
		Cost: []Amount{{Alloys, 50}, {Components, 35}, {Electronics, 10}, {RareElements, 2}}},
	CompAntimatterDrive: {Name: "antimatter drive", Tech: TechAntimatterDrive, Mass: 80 * tonne, Crew: 6,
		Thrust: 2e6, ExhaustVelocity: 1e6,
		Cost: []Amount{{Alloys, 50}, {Components, 50}, {Electronics, 20}, {RareElements, 20}}},
	CompConstructionModule: {Name: "ship construction module", Tech: TechOrbitalAssembly, Mass: 50 * tonne, Power: 200e3, Crew: 5, Yards: 0.1,
		Cost: []Amount{{Alloys, 30}, {Components, 15}, {Electronics, 5}}},
	CompSelfHealingHull: {Name: "self-healing hull", Tech: TechSelfHealingAlloys, Mass: 10 * tonne, HP: 50, Repair: 0.05,
		Cost: []Amount{{Alloys, 10}, {Components, 3}, {RareElements, 1}}},
	CompCryoBerths: {Name: "cryo berths", Tech: TechCryoSuspension, Mass: 20 * tonne, Power: 20e3, Crew: 1, Passengers: 10000, Cryo: true,
		Cost: []Amount{{Alloys, 15}, {Components, 10}, {Electronics, 5}}},
	CompCryoColonyModule: {Name: "cryo colony module", Tech: TechCryoSuspension, Mass: 100 * tonne, Power: 100e3, Crew: 2, Colonists: 8000, Cryo: true, SelfCarried: true,
		Cost: []Amount{{Alloys, 100}, {Components, 60}, {Electronics, 20}}},
	CompECM: {Name: "ECM suite", Tech: TechElectronicWarfare, Mass: 5 * tonne, Power: 500e3, Crew: 1, Jamming: 0.1,
		Cost: []Amount{{Components, 2}, {Electronics, 6}}},
	// Copies its ship as fast as a ship construction module would build it.
	CompVonNeumann: {Name: "von Neumann module", Tech: TechSelfReplicators, Mass: 50 * tonne, Power: 200e3, Replicate: 0.1,
		Cost: []Amount{{Alloys, 25}, {Components, 20}, {Electronics, 10}}},
	CompDroneSwarm: {Name: "drone swarm", Tech: TechSwarmIntelligence, Mass: 20 * tonne, Power: 200e3, Attack: 50,
		Cost: []Amount{{Alloys, 5}, {Components, 12}, {Electronics, 12}}},
}

// passengerDays is the days of supplies colony modules and passenger cabins
// hold for the people they carry.
const passengerDays = 730

// ShipDaysPerTonne is the shipyard-days to build one tonne of dry ship
// mass: one shipyard builds a 100 t ship in a year, about what crewed
// spacecraft and warships take today per tonne of complex hull.
const ShipDaysPerTonne = 3.65

// Part is a component and how many of it a class has.
type Part struct {
	Component ComponentType
	Count     int
}

// ShipClass is a saved ship design.
type ShipClass struct {
	Name    string
	Parts   []Part
	Retired bool // hidden from the shipyard list
}

// ClassStats are the numbers derived from a class.
type ClassStats struct {
	DryMass         float64 // kg
	Thrust          float64 // N
	ExhaustVelocity float64 // m/s
	Propellant      float64 // kg capacity
	Supplies        float64 // crew-days capacity
	Crew, Berths    int
	Automated       bool
	Survey          float64 // survey points per day
	Cargo           float64 // kg capacity
	Colonists       int64
	Passengers      int64
	Asleep          int64 // of the colonists and passengers it can carry, those who use no supplies
	Relay           bool
	Sail            bool
	WarpSpeed       float64 // ly/day; 0 without a warp drive
	WarpFuel        float64 // t of helium-3 capacity
	Attack          float64 // firepower points
	HP              float64 // damage it absorbs, points
	Jamming         float64 // share of enemy fleets' damage it stops
	Troops          float64 // soldiers carried
	Tow             bool
	Skim            float64               // t/day of helium-3 at access 1
	Refine          float64               // t/day of propellant at access 1
	PowerUse        float64               // W
	Reactor         float64               // W made anywhere
	Solar           float64               // W made in Earth's starlight
	Yards           float64               // construction yards
	Repair          float64               // share of its hit points it repairs per day
	Replicate       float64               // shipyards it works as to copy itself
	Cost            [NumResources]float64 // t
	Work            float64               // shipyard-days: days one shipyard takes
}

// Stats derives the class numbers.
func (c *ShipClass) Stats() ClassStats {
	var s ClassStats
	for _, p := range c.Parts {
		comp := &ShipComponents[p.Component]
		n := float64(p.Count)
		s.DryMass += comp.Mass * n
		s.Thrust += comp.Thrust * n
		if comp.IsDrive() {
			s.ExhaustVelocity = comp.ExhaustVelocity
		}
		s.Propellant += comp.Propellant * n
		s.Supplies += comp.Supplies * n
		s.Crew += comp.Crew * p.Count
		s.Berths += comp.Berths * p.Count
		s.Automated = s.Automated || comp.Automation
		s.Survey += comp.Survey * n
		s.Cargo += comp.Cargo * n
		s.Colonists += comp.Colonists * int64(p.Count)
		s.Passengers += comp.Passengers * int64(p.Count)
		if comp.Cryo {
			s.Asleep += (comp.Colonists + comp.Passengers) * int64(p.Count)
		}
		s.Relay = s.Relay || comp.Relay
		s.Sail = s.Sail || comp.Sail
		s.WarpSpeed = max(s.WarpSpeed, comp.WarpSpeed)
		s.WarpFuel += comp.WarpFuel * n
		s.Attack += comp.Attack * n
		s.HP += comp.HP * n
		s.Jamming = 1 - (1-s.Jamming)*math.Pow(1-comp.Jamming, n)
		s.Troops += comp.Troops * n
		s.Tow = s.Tow || comp.Tow
		s.Skim += comp.Skim * n
		s.Refine += comp.Refine * n
		s.Yards += comp.Yards * n
		s.Repair = max(s.Repair, comp.Repair)
		s.Replicate += comp.Replicate * n
		s.PowerUse += comp.Power * n
		s.Reactor += comp.Reactor * n
		s.Solar += comp.Solar * n
		for _, a := range comp.Cost {
			s.Cost[a.Resource] += a.Tonnes * n
		}
		if comp.Work > 0 {
			s.Work += comp.Work * n
		} else {
			s.Work += comp.Mass / tonne * ShipDaysPerTonne * n
		}
	}
	if s.Automated {
		s.Crew = 0
	}
	return s
}

// PeopleCapacity returns how many colonists or passengers a ship of these
// stats carries.
func (s *ClassStats) PeopleCapacity() int64 { return s.Colonists + s.Passengers }

// DeltaV returns the delta-v (m/s) of a ship of these stats carrying
// propellant and cargo (both kg): the rocket equation.
func (s *ClassStats) DeltaV(propellant, cargo float64) float64 {
	dry := s.DryMass + cargo
	return s.ExhaustVelocity * math.Log((dry+propellant)/dry)
}

// Acceleration returns the acceleration (m/s²) at full thrust with
// propellant and cargo (both kg) on board.
func (s *ClassStats) Acceleration(propellant, cargo float64) float64 {
	return s.Thrust / (s.DryMass + cargo + propellant)
}

// PropellantFor returns the propellant (kg) burned for a delta-v of dv
// (m/s), starting with propellant and cargo on board.
func (s *ClassStats) PropellantFor(dv, propellant, cargo float64) float64 {
	m0 := s.DryMass + cargo + propellant
	return m0 * (1 - math.Exp(-dv/s.ExhaustVelocity))
}

// validate checks that a class can fly.
func (c *ShipClass) validate(w *World) error {
	if c.Name == "" {
		return fmt.Errorf("ship class needs a name")
	}
	hulls, drives := 0, map[ComponentType]bool{}
	for _, p := range c.Parts {
		if p.Component >= NumComponents || p.Count <= 0 {
			return fmt.Errorf("%s: bad part %+v", c.Name, p)
		}
		if !w.ComponentAvailable(p.Component) {
			return fmt.Errorf("%s: %s needs a technology first", c.Name, ShipComponents[p.Component].Name)
		}
		if p.Component == CompHull {
			hulls += p.Count
		}
		if ShipComponents[p.Component].IsDrive() {
			drives[p.Component] = true
		}
	}
	s := c.Stats()
	switch {
	case hulls == 0:
		return fmt.Errorf("%s needs a hull frame", c.Name)
	case len(drives) != 1:
		return fmt.Errorf("%s needs exactly one kind of drive", c.Name)
	case s.Propellant == 0:
		return fmt.Errorf("%s needs a propellant tank", c.Name)
	case !s.Automated && s.Berths < s.Crew:
		return fmt.Errorf("%s needs berths for %d crew, has %d", c.Name, s.Crew, s.Berths)
	case !s.Automated && s.Supplies == 0:
		return fmt.Errorf("%s needs supplies for its crew", c.Name)
	case s.Reactor+s.Solar < s.PowerUse:
		return fmt.Errorf("%s needs %.0f kW of power, has %.0f kW", c.Name, s.PowerUse/1e3, (s.Reactor+s.Solar)/1e3)
	}
	return nil
}

// framePayload is the dry mass one hull frame carries, kg.
const framePayload = 125 * tonne

// FramesNeeded returns how many hull frames class c needs to carry its
// other components, except those with a structure of their own.
func (w *World) FramesNeeded(c *ShipClass) int {
	load := 0.0
	for _, p := range c.Parts {
		if comp := &ShipComponents[p.Component]; p.Component != CompHull && !comp.SelfCarried {
			load += comp.Mass * float64(p.Count)
		}
	}
	return max(1, int(math.Ceil(load/framePayload*w.Modifier(ModHullNeed)-1e-9)))
}

// Frames returns how many hull frames class c has.
func (c *ShipClass) Frames() int {
	n := 0
	for _, p := range c.Parts {
		if p.Component == CompHull {
			n += p.Count
		}
	}
	return n
}

// ComponentAvailable reports whether component t can be built.
func (w *World) ComponentAvailable(t ComponentType) bool {
	tech := ShipComponents[t].Tech
	return tech == NoTech || w.Research.Known[tech]
}

// ClassAvailable reports whether every component of class c can be built.
// Starting classes stay hidden from the shipyard and designer lists until
// it does.
func (w *World) ClassAvailable(c *ShipClass) bool {
	for _, p := range c.Parts {
		if p.Component >= NumComponents || !w.ComponentAvailable(p.Component) {
			return false
		}
	}
	return true
}

// StartingClasses are the ship classes every game starts with. Those whose
// components need unknown technologies are hidden until they are known.
func StartingClasses() []ShipClass {
	return []ShipClass{
		{Name: "Pathfinder survey ship", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 12},
			{CompSurveySensors, 1}, {CompQuarters, 1}, {CompSupplies, 4}, {CompFissionReactor, 1}}},
		{Name: "Mule freighter", Parts: []Part{{CompHull, 2}, {CompThermalRocket, 2}, {CompTank, 40},
			{CompCargo, 2}, {CompQuarters, 1}, {CompSupplies, 2}, {CompSolarArray, 1}}},
		{Name: "Ark colony ship", Parts: []Part{{CompHull, 4}, {CompThermalRocket, 4}, {CompBulkTank, 430},
			{CompColonyModule, 1}, {CompCargo, 2}, {CompQuarters, 1}, {CompSupplies, 3}, {CompFissionReactor, 1}}},
		{Name: "Wayfarer scout", Parts: []Part{{CompHull, 2}, {CompFusionDrive, 1}, {CompTank, 12},
			{CompWarpDrive, 1}, {CompWarpTank, 4}, {CompSurveySensors, 1}, {CompRelay, 1},
			{CompQuarters, 2}, {CompSupplies, 3}, {CompFissionReactor, 1}}},
		{Name: "Drover FTL freighter", Parts: []Part{{CompHull, 3}, {CompFusionDrive, 2}, {CompTank, 8},
			{CompWarpDrive, 1}, {CompWarpTank, 6}, {CompCargo, 3}, {CompQuarters, 2}, {CompSupplies, 3}, {CompFissionReactor, 1}}},
		{Name: "Exodus FTL colony ship", Parts: []Part{{CompHull, 5}, {CompFusionDrive, 3}, {CompBulkTank, 30},
			{CompWarpDrive, 1}, {CompWarpTank, 6}, {CompColonyModule, 1}, {CompCargo, 2},
			{CompQuarters, 2}, {CompSupplies, 4}, {CompFissionReactor, 1}}},
		{Name: "Caravel passenger liner", Parts: []Part{{CompHull, 2}, {CompThermalRocket, 2}, {CompBulkTank, 10},
			{CompPassengerCabin, 3}, {CompQuarters, 1}, {CompSupplies, 2}, {CompSolarArray, 1}}},
		{Name: "Sentinel frigate", Parts: []Part{{CompHull, 4}, {CompThermalRocket, 2}, {CompTank, 30},
			{CompInterceptors, 3}, {CompQuarters, 1}, {CompSupplies, 3}, {CompFissionReactor, 1}}},
		{Name: "Lancer warp gunship", Parts: []Part{{CompHull, 3}, {CompFusionDrive, 2}, {CompTank, 8},
			{CompWarpDrive, 1}, {CompWarpTank, 4}, {CompCoilgun, 4}, {CompArmor, 3},
			{CompQuarters, 3}, {CompSupplies, 3}, {CompFusionReactor, 1}}},
		{Name: "Legion troop ship", Parts: []Part{{CompHull, 3}, {CompFusionDrive, 2}, {CompTank, 8},
			{CompWarpDrive, 1}, {CompWarpTank, 4}, {CompTroopBay, 2}, {CompQuarters, 2}, {CompSupplies, 3}, {CompFissionReactor, 1}}},
		{Name: "Scoop helium-3 skimmer", Parts: []Part{{CompHull, 2}, {CompFusionDrive, 1}, {CompTank, 12},
			{CompSkimmer, 2}, {CompRefinery, 1}, {CompCargo, 1}, {CompQuarters, 1}, {CompSupplies, 2}, {CompFusionReactor, 1}}},
		{Name: "Prospector survey ship", Parts: []Part{{CompHull, 1}, {CompFusionDrive, 1}, {CompTank, 4},
			{CompSurveySensors, 1}, {CompRefinery, 1}, {CompQuarters, 1}, {CompSupplies, 3}, {CompFusionReactor, 1}}},
	}
}
