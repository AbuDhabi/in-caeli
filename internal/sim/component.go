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
	Tech            TechID  // unlocking technology, or NoTech
	Mass            float64 // kg, dry
	Crew            int     // people needed to run it
	Berths          int     // people it houses
	Thrust          float64 // N
	ExhaustVelocity float64 // m/s
	Propellant      float64 // kg of propellant it holds
	Supplies        float64 // crew-days of supplies it holds
	Automation      bool    // the ship needs no crew
	Survey          float64 // survey points per day
	Colonists       int64   // people it carries to a new colony
	Passengers      int64   // people it carries between colonies; cannot found one
	Cryo            bool    // its colonists or passengers sleep and use no supplies
	Relay           bool    // FTL communication
	Sail            bool    // laser sail stations push the ship
	WarpSpeed       float64 // ly/day
	WarpFuel        float64 // t of helium-3 it holds
	Attack          float64 // firepower points; see docs/design/ships.md#conflict
	HP              float64 // damage it absorbs, points
	Jamming         float64 // share of enemy fleets' damage it stops at the body it orbits
	Troops          float64 // soldiers it carries
	Tow             bool    // can take another ship in tow
	Skim            float64 // t/day of helium-3 it scoops from a giant at richness 1
	Refine          float64 // t/day of propellant it makes from a giant's volatiles at richness 1
	Power           float64 // W it uses while working
	Reactor         float64 // W a reactor makes anywhere
	Solar           float64 // W a solar array makes in Earth's starlight (1 AU from the Sun)
	Build           float64 // industry points a day it adds at a colony it orbits
	Repair          float64 // share of the ship's hit points it restores per day
	Replicate       float64 // industry points a day it makes toward a copy of its ship
	SelfCarried     bool    // has its own structure, so it needs no hull frames
}

// IsDrive reports whether c is a drive.
func (c *Component) IsDrive() bool { return c.Thrust > 0 }

const tonne = 1000 // kg

// ShipComponents is the component table, indexed by ComponentType. Ships fly
// straight lines, which is slower than real transfer orbits, so the starting
// drive is a nuclear thermal rocket (about 19 km/s with full tanks): about
// six months to Mars at a good alignment, as ships.md asks.
var ShipComponents = [NumComponents]Component{
	CompHull: {Name: "hull frame", Tech: NoTech, Mass: 20 * tonne, HP: 50},
	CompThermalRocket: {Name: "nuclear thermal rocket", Tech: NoTech, Mass: 10 * tonne, Crew: 2,
		Thrust: 3e5, ExhaustVelocity: 9000},
	CompFusionDrive: {Name: "fusion drive", Tech: TechFusionDrive, Mass: 40 * tonne, Crew: 4,
		Thrust: 4e5, ExhaustVelocity: 2e5},
	CompTank:            {Name: "propellant tank", Tech: NoTech, Mass: 2 * tonne, Propellant: 40 * tonne},
	CompSupplies:        {Name: "supply store", Tech: NoTech, Mass: 2 * tonne, Supplies: 3000},
	CompQuarters:        {Name: "crew quarters", Tech: NoTech, Mass: 10 * tonne, Power: 30e3, Berths: 10},
	CompAutomationCore:  {Name: "autonomous probe core", Tech: TechAutonomousProbes, Mass: 1 * tonne, Power: 1e3, Automation: true},
	CompSurveySensors:   {Name: "survey sensors", Tech: NoTech, Mass: 3 * tonne, Power: 10e3, Crew: 2, Survey: 1},
	CompSurveyTelescope: {Name: "survey telescope", Tech: TechSurveyTelescopes, Mass: 5 * tonne, Power: 20e3, Crew: 2, Survey: 3},
	CompColonyModule:    {Name: "colony module", Tech: NoTech, Mass: 10000 * tonne, Power: 100e3, Crew: 2, Colonists: 8000, Supplies: 8000 * passengerDays, SelfCarried: true},
	CompRelay:           {Name: "entanglement relay", Tech: TechEntanglementRelay, Mass: 2 * tonne, Power: 20e3, Relay: true},
	CompWarpDrive:       {Name: "warp drive", Tech: TechWarpDrive, Mass: 60 * tonne, Crew: 4, WarpSpeed: 0.1},
	CompWarpTank:        {Name: "warp fuel tank", Tech: TechWarpDrive, Mass: 2 * tonne, WarpFuel: 20},
	CompInterceptors:    {Name: "kinetic interceptor", Tech: TechKineticInterceptors, Mass: 10 * tonne, Power: 20e3, Crew: 2, Attack: 10},
	CompCoilgun:         {Name: "coilgun", Tech: TechCoilguns, Mass: 20 * tonne, Power: 500e3, Crew: 3, Attack: 25},
	CompLaser:           {Name: "laser battery", Tech: TechLasers, Mass: 15 * tonne, Power: 1e6, Crew: 2, Attack: 30},
	CompShapedCharge:    {Name: "nuclear shaped charge", Tech: TechShapedCharges, Mass: 10 * tonne, Power: 10e3, Crew: 2, Attack: 40},
	CompArmor:           {Name: "composite armor", Tech: TechCompositeArmor, Mass: 20 * tonne, HP: 100},
	CompWhipple:         {Name: "Whipple shield", Tech: TechWhippleShielding, Mass: 5 * tonne, HP: 40},
	// 20 t of cabin and 730 t of supplies, which take no shipyard work.
	CompPassengerCabin: {Name: "passenger cabin", Tech: NoTech, Mass: (20 + 2000*passengerDays*personSupplies) * tonne, Power: 20e3, Crew: 1,
		Passengers: 2000, Supplies: 2000 * passengerDays, SelfCarried: true},
	CompTroopBay: {Name: "troop bay", Tech: TechMilitaryDoctrine, Mass: 20 * tonne, Power: 50e3, Crew: 1, Troops: 1000},
	CompTowRig:   {Name: "tow rig", Tech: NoTech, Mass: 5 * tonne, Crew: 1, Tow: true},
	CompSkimmer:  {Name: "helium-3 skimmer", Tech: TechGasGiantHarvesting, Mass: 15 * tonne, Power: 200e3, Crew: 2, Skim: 50},
	CompRefinery: {Name: "propellant refinery", Tech: TechGasGiantHarvesting, Mass: 15 * tonne, Power: 1e6, Crew: 2, Refine: 20},
	// Roll-out arrays of about 100 W/kg; output falls with the square of
	// the distance from the star.
	CompSolarArray: {Name: "solar array", Tech: NoTech, Mass: 1 * tonne, Solar: 100e3},
	// A space fission reactor with its radiators, about 50 W/kg; its core
	// load lasts the ship's life.
	CompFissionReactor: {Name: "fission reactor", Tech: NoTech, Mass: 4 * tonne, Reactor: 200e3},
	CompFusionReactor:  {Name: "fusion reactor", Tech: TechFusionReactor, Mass: 20 * tonne, Reactor: 5e6},
	// Warp drive upgrades from random Physics technologies. A class flies at
	// the speed of its fastest drive, so old designs must be redone.
	CompTunedWarpDrive:   {Name: "tuned warp drive", Tech: TechTunedWarpCoils, Mass: 60 * tonne, Crew: 4, WarpSpeed: 0.15},
	CompShapedWarpDrive:  {Name: "shaped-field warp drive", Tech: TechShapedFieldWarp, Mass: 60 * tonne, Crew: 4, WarpSpeed: 0.25},
	CompLatticeWarpDrive: {Name: "lattice warp drive", Tech: TechLatticeWarp, Mass: 70 * tonne, Crew: 4, WarpSpeed: 0.4},
	// Later weapons and armor from random Military technologies. Point
	// defense counts as armor: it stops hits rather than dealing them.
	CompPointDefense:      {Name: "point defense laser", Tech: TechPointDefense, Mass: 8 * tonne, Power: 500e3, Crew: 1, HP: 60},
	CompRailgun:           {Name: "railgun", Tech: TechRailguns, Mass: 25 * tonne, Power: 2e6, Crew: 3, Attack: 45},
	CompReactiveArmor:     {Name: "reactive armor", Tech: TechReactiveArmor, Mass: 25 * tonne, HP: 150},
	CompHeatSinkArmor:     {Name: "heat-sink armor", Tech: TechDropletRadiators, Mass: 10 * tonne, Power: 50e3, HP: 70},
	CompParticleBeam:      {Name: "particle beam", Tech: TechParticleBeams, Mass: 30 * tonne, Power: 5e6, Crew: 3, Attack: 60},
	CompBoronNitrideArmor: {Name: "boron nitride armor", Tech: TechBoronNitrideArmor, Mass: 20 * tonne, HP: 200},
	CompXRayLaser:         {Name: "X-ray laser warhead", Tech: TechXRayLasers, Mass: 12 * tonne, Power: 10e3, Crew: 2, Attack: 70},
	CompMagneticShield:    {Name: "magnetic shield", Tech: TechPlasmaMagnetospheres, Mass: 10 * tonne, Power: 2e6, Crew: 1, HP: 120},
	CompKillVehicle:       {Name: "relativistic kill vehicle", Tech: TechRelativisticWeapons, Mass: 30 * tonne, Power: 20e3, Crew: 2, Attack: 120},
	// A plain welded tank for ships that carry a colony module.
	CompBulkTank:  {Name: "bulk propellant tank", Tech: NoTech, Mass: 100 * tonne, Propellant: 2000 * tonne, SelfCarried: true},
	CompLaserSail: {Name: "laser sail", Tech: TechLaserSails, Mass: 5 * tonne, Sail: true},
	// Later sublight drives from random Physics technologies.
	CompPulsedFusionDrive: {Name: "pulsed fusion drive", Tech: TechPulsedFusion, Mass: 60 * tonne, Crew: 4,
		Thrust: 1e6, ExhaustVelocity: 4e5},
	CompAntimatterDrive: {Name: "antimatter drive", Tech: TechAntimatterDrive, Mass: 80 * tonne, Crew: 6,
		Thrust: 2e6, ExhaustVelocity: 1e6},
	CompConstructionModule: {Name: "ship construction module", Tech: TechOrbitalAssembly, Mass: 50 * tonne, Power: 200e3, Crew: 5, Build: 2},
	CompSelfHealingHull:    {Name: "self-healing hull", Tech: TechSelfHealingAlloys, Mass: 10 * tonne, HP: 50, Repair: 0.05},
	CompCryoBerths:         {Name: "cryo berths", Tech: TechCryoSuspension, Mass: 20 * tonne, Power: 20e3, Crew: 1, Passengers: 10000, Cryo: true},
	CompCryoColonyModule:   {Name: "cryo colony module", Tech: TechCryoSuspension, Mass: 6350 * tonne, Power: 100e3, Crew: 2, Colonists: 8000, Cryo: true, SelfCarried: true},
	CompECM:                {Name: "ECM suite", Tech: TechElectronicWarfare, Mass: 5 * tonne, Power: 500e3, Crew: 1, Jamming: 0.1},
	CompVonNeumann:         {Name: "von Neumann module", Tech: TechSelfReplicators, Mass: 50 * tonne, Power: 200e3, Replicate: 5},
	CompDroneSwarm:         {Name: "drone swarm", Tech: TechSwarmIntelligence, Mass: 20 * tonne, Power: 200e3, Attack: 50},
}

// passengerDays is the days of supplies colony modules and passenger cabins
// hold for the people they carry.
const passengerDays = 730

// personSupplies is the mass of the supplies one person uses a day, t.
const personSupplies = 5e-4

// ShipPointsPerTonne is the industry points one tonne of dry ship mass
// costs, whatever the component, until the modules of roadmap M14.5 have
// prices of their own.
const ShipPointsPerTonne = 10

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
	Skim            float64 // t/day of helium-3 at richness 1
	Refine          float64 // t/day of propellant at richness 1
	PowerUse        float64 // W
	Reactor         float64 // W made anywhere
	Solar           float64 // W made in Earth's starlight
	Build           float64 // industry points a day it adds at a colony
	Repair          float64 // share of its hit points it repairs per day
	Replicate       float64 // industry points a day toward a copy of itself
	Points          float64 // industry points to build one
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
		s.Build += comp.Build * n
		s.Repair = max(s.Repair, comp.Repair)
		s.Replicate += comp.Replicate * n
		s.PowerUse += comp.Power * n
		s.Reactor += comp.Reactor * n
		s.Solar += comp.Solar * n
	}
	s.Points = s.DryMass / tonne * ShipPointsPerTonne
	if s.Automated {
		s.Crew = 0
	}
	return s
}

// PeopleCapacity returns how many colonists or passengers a ship of these
// stats carries.
func (s *ClassStats) PeopleCapacity() int64 { return s.Colonists + s.Passengers }

// DeltaV returns the delta-v (m/s) of a ship of these stats carrying
// propellant and cargo (both kg; cargo is a towed ship): the rocket equation.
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
		{Name: "Ark colony ship", Parts: []Part{{CompHull, 4}, {CompThermalRocket, 4}, {CompBulkTank, 36},
			{CompColonyModule, 1}, {CompQuarters, 1}, {CompSupplies, 3}, {CompFissionReactor, 1}}},
		{Name: "Wayfarer scout", Parts: []Part{{CompHull, 2}, {CompFusionDrive, 1}, {CompTank, 12},
			{CompWarpDrive, 1}, {CompWarpTank, 4}, {CompSurveySensors, 1}, {CompRelay, 1},
			{CompQuarters, 2}, {CompSupplies, 3}, {CompFissionReactor, 1}}},
		{Name: "Exodus FTL colony ship", Parts: []Part{{CompHull, 5}, {CompFusionDrive, 3}, {CompBulkTank, 3},
			{CompWarpDrive, 1}, {CompWarpTank, 6}, {CompColonyModule, 1},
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
		{Name: "Prospector survey ship", Parts: []Part{{CompHull, 1}, {CompFusionDrive, 1}, {CompTank, 4},
			{CompSurveySensors, 1}, {CompRefinery, 1}, {CompQuarters, 1}, {CompSupplies, 3}, {CompFusionReactor, 1}}},
	}
}
