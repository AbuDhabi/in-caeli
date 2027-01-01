package sim

import (
	"fmt"
	"math"
	"slices"
)

// NoTech marks a module available from the start.
const NoTech TechID = -1

// ComponentType identifies a ship module. It is the index in ShipComponents.
type ComponentType uint8

const (
	// Structure and crew.
	CompHull ComponentType = iota
	CompQuarters
	CompSupplies
	CompAutomation
	CompSolarReactor
	CompReactor
	CompSelfHealingHull
	// Propulsion.
	CompThermalRocket
	CompFusionDrive
	CompPulsedFusionDrive
	CompAntimatterDrive
	CompTank
	CompLaserSail
	CompWarpDrive
	CompTunedWarpDrive
	CompShapedWarpDrive
	CompLatticeWarpDrive
	CompWarpTank
	CompScoops
	// People.
	CompColony
	CompCryoColony
	CompPassenger
	CompCryoPassenger
	CompTroopBay
	CompCryoTroopBay
	// Work.
	CompSurvey
	CompConstruction
	CompRelay
	CompTug
	CompVonNeumann
	// Weapons.
	CompInterceptors
	CompCoilgun
	CompLaser
	CompShapedCharge
	CompRailgun
	CompParticleBeam
	CompXRayLaser
	CompKillVehicle
	// Defenses.
	CompArmor
	CompReactiveArmor
	CompHeatSinkArmor
	CompBoronNitrideArmor
	CompWhipple
	CompPointDefense
	CompMagneticShield
	CompECM

	// Added later: saves refer to modules by their number.
	CompCargo
	CompRecycling
	CompTerraformer
	CompRefueling

	NumComponents

	numWeapons = CompKillVehicle - CompInterceptors + 1
)

// Component is a module of a ship. See docs/design/ships.md#modules.
type Component struct {
	Name            string
	Tech            TechID  // unlocking technology, or NoTech
	Mass            float64 // kg, dry
	Crew            int     // people needed to run it
	Power           float64 // W it uses while working
	Points          float64 // industry points it costs
	Berths          int     // people it houses
	Thrust          float64 // N
	ExhaustVelocity float64 // m/s
	Propellant      float64 // kg of propellant it holds
	Supplies        float64 // person-days of supplies it holds
	Recycles        int64   // people aboard it feeds from their waste, who use no supplies
	Automates       float64 // kg of dry ship mass it flies without a crew
	Survey          float64 // survey points per day
	Terraforms      bool    // can deploy as an atmospheric processor
	Colonists       int64   // people it carries to a new colony
	Passengers      int64   // people it carries between colonies; cannot found one
	Troops          float64 // soldiers it carries
	Cargo           float64 // t of trade goods it holds
	Cryo            bool    // the people it carries sleep and use no supplies
	Relay           bool    // FTL communication
	Sail            bool    // propulsion lasers push the ship
	WarpSpeed       float64 // ly/day
	WarpFuel        float64 // t of helium-3 it holds
	Scoop           float64 // t/day each of propellant and of helium-3 it takes from a giant
	Refuels         bool    // can fill the tanks of other ships from its own
	Attack          float64 // firepower points; see docs/design/ships.md#conflict
	Range           float64 // m a weapon reaches
	Salvos          int     // hours a missile weapon can fire before it needs a munitions factory; 0 for weapons that never run out
	HP              float64 // damage it absorbs, points
	Intercept       float64 // damage points of missiles an hour it stops
	Jamming         float64 // share of enemy shots and missiles it makes miss at the body it orbits
	Tow             bool    // can take another ship in tow
	Reactor         float64 // W a nuclear reactor makes anywhere
	Solar           float64 // W a solar reactor makes in Earth's starlight (1 AU from the Sun)
	Build           float64 // industry points a day it adds at a colony it orbits
	Repair          float64 // share of the ship's hit points it restores per day
	Replicate       float64 // industry points a day it makes toward a copy of its ship
}

// IsDrive reports whether c is a sublight drive.
func (c *Component) IsDrive() bool { return c.Thrust > 0 }

const (
	tonne    = 1000                 // kg
	kilowatt = 1000                 // W
	peopleIn = 10000                // people in a colony or passenger module
	peopleBy = peopleIn * 730       // person-days of supplies for them: two years
	troopsBy = 180 / personSupplies // person-days of supplies in a troop bay: a year
)

// personSupplies is the mass of the supplies one person uses a day, t.
const personSupplies = 5e-4

// ShipComponents is the module table, indexed by ComponentType. A test
// compares it with the tables in docs/design/ships.md.
var ShipComponents = [NumComponents]Component{
	CompHull:            {Name: "hull", Tech: TechSpaceIndustry, Mass: 20 * tonne, Points: 500, HP: 50},
	CompQuarters:        {Name: "crew quarters", Tech: TechSpaceIndustry, Mass: 15 * tonne, Power: 40 * kilowatt, Points: 500, Berths: 20},
	CompSupplies:        {Name: "supply store", Tech: TechSpaceIndustry, Mass: 4 * tonne, Points: 250, Supplies: 3000},
	CompAutomation:      {Name: "automation", Tech: TechAutonomousProbes, Mass: 1 * tonne, Power: 1 * kilowatt, Points: 1000, Automates: 1000 * tonne},
	CompSolarReactor:    {Name: "solar reactor", Tech: TechSpaceIndustry, Mass: 1 * tonne, Points: 100, Solar: 100 * kilowatt},
	CompReactor:         {Name: "nuclear reactor", Tech: TechSpaceIndustry, Mass: 20 * tonne, Crew: 1, Points: 2500, Reactor: 1000 * kilowatt},
	CompSelfHealingHull: {Name: "self-healing hull", Tech: TechSelfHealingAlloys, Mass: 10 * tonne, Points: 4000, HP: 50, Repair: 0.05},

	CompThermalRocket:     {Name: "nuclear thermal rocket", Tech: TechSpaceIndustry, Mass: 10 * tonne, Crew: 2, Points: 2500, Thrust: 3e5, ExhaustVelocity: 9000},
	CompFusionDrive:       {Name: "fusion drive", Tech: TechFusionDrive, Mass: 40 * tonne, Crew: 4, Points: 12000, Thrust: 4e5, ExhaustVelocity: 2e5},
	CompPulsedFusionDrive: {Name: "pulsed fusion drive", Tech: TechPulsedFusion, Mass: 60 * tonne, Crew: 4, Points: 25000, Thrust: 1e6, ExhaustVelocity: 4e5},
	CompAntimatterDrive:   {Name: "antimatter drive", Tech: TechAntimatterDrive, Mass: 80 * tonne, Crew: 6, Points: 50000, Thrust: 2e6, ExhaustVelocity: 1e6},
	CompTank:              {Name: "propellant tank", Tech: TechSpaceIndustry, Mass: 20 * tonne, Points: 250, Propellant: 500 * tonne},
	CompLaserSail:         {Name: "laser sail", Tech: TechLaserSails, Mass: 5 * tonne, Points: 1500, Sail: true},
	CompWarpDrive:         {Name: "warp drive", Tech: TechWarpDrive, Mass: 60 * tonne, Crew: 4, Points: 25000, WarpSpeed: 0.1},
	CompTunedWarpDrive:    {Name: "tuned warp drive", Tech: TechTunedWarpCoils, Mass: 60 * tonne, Crew: 4, Points: 32000, WarpSpeed: 0.15},
	CompShapedWarpDrive:   {Name: "shaped-field warp drive", Tech: TechShapedFieldWarp, Mass: 60 * tonne, Crew: 4, Points: 42000, WarpSpeed: 0.25},
	CompLatticeWarpDrive:  {Name: "lattice warp drive", Tech: TechLatticeWarp, Mass: 70 * tonne, Crew: 4, Points: 60000, WarpSpeed: 0.4},
	CompWarpTank:          {Name: "warp fuel tank", Tech: TechWarpDrive, Mass: 2 * tonne, Points: 500, WarpFuel: 20},
	CompScoops:            {Name: "fuel scoops", Tech: TechGasGiantHarvesting, Mass: 30 * tonne, Crew: 4, Power: 800 * kilowatt, Points: 7500, Scoop: 50},

	CompColony:        {Name: "colony", Tech: TechSpaceIndustry, Mass: 10000 * tonne, Crew: 20, Power: 1000 * kilowatt, Points: 100000, Colonists: peopleIn, Supplies: peopleBy},
	CompCryoColony:    {Name: "cryo colony", Tech: TechCryoSuspension, Mass: 6350 * tonne, Crew: 20, Power: 1000 * kilowatt, Points: 125000, Colonists: peopleIn, Cryo: true},
	CompPassenger:     {Name: "passenger", Tech: TechSpaceIndustry, Mass: 6000 * tonne, Crew: 20, Power: 500 * kilowatt, Points: 40000, Passengers: peopleIn, Supplies: peopleBy},
	CompCryoPassenger: {Name: "cryo passenger", Tech: TechCryoSuspension, Mass: 2350 * tonne, Crew: 10, Power: 500 * kilowatt, Points: 50000, Passengers: peopleIn, Cryo: true},
	CompTroopBay:      {Name: "troop bay", Tech: TechKineticInterceptors, Mass: 200 * tonne, Crew: 1, Power: 50 * kilowatt, Points: 2000, Troops: 1000, Supplies: troopsBy},
	CompCryoTroopBay:  {Name: "cryo troop bay", Tech: TechCryoSuspension, Mass: 30 * tonne, Crew: 1, Power: 50 * kilowatt, Points: 3000, Troops: 1000, Cryo: true},

	CompSurvey:       {Name: "survey", Tech: TechSpaceIndustry, Mass: 3 * tonne, Crew: 2, Power: 10 * kilowatt, Points: 2500, Survey: 1},
	CompConstruction: {Name: "construction", Tech: TechOrbitalAssembly, Mass: 2000 * tonne, Crew: 200, Power: 1000 * kilowatt, Points: 100000, Build: 2},
	CompRelay:        {Name: "entanglement relay", Tech: TechEntanglementRelay, Mass: 2 * tonne, Power: 20 * kilowatt, Points: 2500, Relay: true},
	CompTug:          {Name: "tug", Tech: TechAsteroidCapture, Mass: 5 * tonne, Crew: 1, Points: 1500, Tow: true},
	CompVonNeumann:   {Name: "von Neumann", Tech: TechSelfReplicators, Mass: 50 * tonne, Power: 200 * kilowatt, Points: 25000, Replicate: 5},

	CompInterceptors: {Name: "kinetic interceptor", Tech: TechKineticInterceptors, Mass: 10 * tonne, Crew: 2, Power: 20 * kilowatt, Points: 2500, Attack: 10, Range: 1e8, Salvos: missileSalvos},
	CompCoilgun:      {Name: "coilgun", Tech: TechCoilguns, Mass: 20 * tonne, Crew: 3, Power: 500 * kilowatt, Points: 4000, Attack: 25, Range: 5e7},
	CompLaser:        {Name: "laser battery", Tech: TechLasers, Mass: 15 * tonne, Crew: 2, Power: 1000 * kilowatt, Points: 5000, Attack: 30, Range: 1e8},
	CompShapedCharge: {Name: "nuclear shaped charge", Tech: TechShapedCharges, Mass: 10 * tonne, Crew: 2, Power: 10 * kilowatt, Points: 6000, Attack: 40, Range: 2e8, Salvos: missileSalvos},
	CompRailgun:      {Name: "railgun", Tech: TechRailguns, Mass: 25 * tonne, Crew: 3, Power: 2000 * kilowatt, Points: 7000, Attack: 45, Range: 8e7},
	CompParticleBeam: {Name: "particle beam", Tech: TechParticleBeams, Mass: 30 * tonne, Crew: 3, Power: 5000 * kilowatt, Points: 9000, Attack: 60, Range: 1.5e8},
	CompXRayLaser:    {Name: "X-ray laser missile", Tech: TechXRayLasers, Mass: 12 * tonne, Crew: 2, Power: 10 * kilowatt, Points: 11000, Attack: 70, Range: 4e8, Salvos: missileSalvos},
	CompKillVehicle:  {Name: "relativistic kill vehicle", Tech: TechRelativisticWeapons, Mass: 30 * tonne, Crew: 2, Power: 20 * kilowatt, Points: 18000, Attack: 120, Range: 1e9, Salvos: missileSalvos},

	CompArmor:             {Name: "composite armor", Tech: TechCompositeArmor, Mass: 20 * tonne, Points: 1500, HP: 100},
	CompReactiveArmor:     {Name: "reactive armor", Tech: TechReactiveArmor, Mass: 25 * tonne, Points: 2500, HP: 150},
	CompHeatSinkArmor:     {Name: "heat-sink armor", Tech: TechDropletRadiators, Mass: 20 * tonne, Power: 50 * kilowatt, Points: 3000, HP: 175},
	CompBoronNitrideArmor: {Name: "boron nitride armor", Tech: TechBoronNitrideArmor, Mass: 20 * tonne, Points: 4000, HP: 200},
	CompWhipple:           {Name: "Whipple shield", Tech: TechWhippleShielding, Mass: 5 * tonne, Points: 750, Intercept: 5},
	CompPointDefense:      {Name: "point defense laser", Tech: TechPointDefense, Mass: 8 * tonne, Crew: 1, Power: 500 * kilowatt, Points: 2500, Intercept: 8},
	CompMagneticShield:    {Name: "magnetic shield", Tech: TechPlasmaMagnetospheres, Mass: 10 * tonne, Crew: 1, Power: 2000 * kilowatt, Points: 5000, Intercept: 15},
	CompECM:               {Name: "ECM suite", Tech: TechElectronicWarfare, Mass: 5 * tonne, Crew: 1, Power: 500 * kilowatt, Points: 3000, Jamming: 0.1},

	CompCargo: {Name: "cargo hold", Tech: TechSpaceIndustry, Mass: 100 * tonne, Points: 1000, Cargo: 1000},

	CompRecycling: {Name: "waste recycling", Tech: TechLifeSupport, Mass: 4 * tonne, Power: 20 * kilowatt, Points: 500, Recycles: 20},

	CompTerraformer: {Name: "terraformer", Tech: TechAtmosphericProcessors, Mass: 20000 * tonne, Power: 1000 * kilowatt, Points: 200000, Terraforms: true},

	CompRefueling: {Name: "refueling", Tech: TechSpaceIndustry, Mass: 20 * tonne, Crew: 2, Power: 50 * kilowatt, Points: 2000, Refuels: true},
}

// Part is a module and how many of it a class has.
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
	Supplies        float64 // person-days capacity
	Recycles        int64   // people fed by waste recycling, who use no supplies
	Crew, Berths    int
	Automated       bool    // needs no crew: enough automation for its mass
	Automation      int     // automation modules
	Survey          float64 // survey points per day
	Colonists       int64
	Passengers      int64
	Asleep          int64   // of the colonists and passengers it can carry, those who use no supplies
	Troops          float64 // soldiers carried
	Cargo           float64 // t of trade goods it can carry
	TroopsAsleep    float64 // of the soldiers it can carry, those who use no supplies
	Relay           bool
	Terraforms      bool
	Sail            bool
	WarpSpeed       float64         // ly/day; 0 without a warp drive
	WarpFuel        float64         // t of helium-3 capacity
	Attack          float64         // firepower points
	Weapons         [numWeapons]int // modules of each weapon, from CompInterceptors on
	HP              float64         // damage it absorbs, points
	Intercept       float64         // damage points of missiles an hour it stops
	Jamming         float64         // share of enemy shots and missiles it makes miss
	Tow             bool
	Scoop           float64 // t/day each of propellant and of helium-3 at a giant
	Refuels         bool    // it can refuel other ships
	PowerUse        float64 // W; see World.Power for what technologies change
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
	automates := 0.0 // kg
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
		s.Recycles += comp.Recycles * int64(p.Count)
		s.Crew += comp.Crew * p.Count
		s.Berths += comp.Berths * p.Count
		automates += comp.Automates * n
		s.Survey += comp.Survey * n
		s.Colonists += comp.Colonists * int64(p.Count)
		s.Passengers += comp.Passengers * int64(p.Count)
		if comp.Cryo {
			s.Asleep += (comp.Colonists + comp.Passengers) * int64(p.Count)
			s.TroopsAsleep += comp.Troops * n
		}
		s.Relay = s.Relay || comp.Relay
		s.Terraforms = s.Terraforms || comp.Terraforms
		s.Sail = s.Sail || comp.Sail
		s.WarpSpeed = max(s.WarpSpeed, comp.WarpSpeed)
		s.WarpFuel += comp.WarpFuel * n
		s.Attack += comp.Attack * n
		if comp.Attack > 0 {
			s.Weapons[p.Component-CompInterceptors] += p.Count
		}
		s.HP += comp.HP * n
		s.Intercept += comp.Intercept * n
		s.Jamming = 1 - (1-s.Jamming)*math.Pow(1-comp.Jamming, n)
		s.Troops += comp.Troops * n
		s.Cargo += comp.Cargo * n
		s.Tow = s.Tow || comp.Tow
		s.Scoop += comp.Scoop * n
		s.Refuels = s.Refuels || comp.Refuels
		s.Build += comp.Build * n
		s.Repair = max(s.Repair, comp.Repair)
		s.Replicate += comp.Replicate * n
		s.PowerUse += comp.Power * n
		s.Points += comp.Points * n
		s.Reactor += comp.Reactor * n
		s.Solar += comp.Solar * n
	}
	s.Automation = c.Count(CompAutomation)
	if s.Automated = automates >= s.DryMass; s.Automated {
		s.Crew = 0
	}
	return s
}

// PeopleCapacity returns how many colonists or passengers a ship of these
// stats carries.
func (s *ClassStats) PeopleCapacity() int64 { return s.Colonists + s.Passengers }

// DeltaV returns the delta-v (m/s) of a ship of these stats carrying
// propellant and cargo (both kg; see World.carried): the rocket equation.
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
	drives := map[ComponentType]bool{}
	for _, p := range c.Parts {
		if p.Component >= NumComponents || p.Count <= 0 {
			return fmt.Errorf("%s: bad part %+v", c.Name, p)
		}
		if !w.ComponentAvailable(p.Component) {
			return fmt.Errorf("%s: %s needs a technology first", c.Name, ShipComponents[p.Component].Name)
		}
		if ShipComponents[p.Component].IsDrive() {
			drives[p.Component] = true
		}
	}
	s := c.Stats()
	switch {
	case len(drives) != 1:
		return fmt.Errorf("%s needs exactly one kind of sublight drive", c.Name)
	case s.Propellant == 0:
		return fmt.Errorf("%s needs a propellant tank", c.Name)
	case c.Count(CompHull) < w.HullsNeeded(c):
		return fmt.Errorf("%s needs %d hulls for its mass, has %d", c.Name, w.HullsNeeded(c), c.Count(CompHull))
	case !s.Automated && s.Berths < s.Crew && c.Count(CompAutomation) > 0:
		return fmt.Errorf("%s needs %d automation modules for its mass, has %d", c.Name, c.automationNeeded(), c.Count(CompAutomation))
	case !s.Automated && s.Berths < s.Crew:
		return fmt.Errorf("%s needs berths for %d crew, has %d", c.Name, s.Crew, s.Berths)
	case !s.Automated && s.Supplies == 0 && s.Recycles < int64(s.Crew):
		return fmt.Errorf("%s needs supplies for its crew", c.Name)
	}
	if use, nuclear, solar := w.Power(&s); nuclear+solar < use {
		return fmt.Errorf("%s needs %.0f kW of power, has %.0f kW", c.Name, use/kilowatt, (nuclear+solar)/kilowatt)
	}
	return nil
}

// Count returns how many modules of type t class c has.
func (c *ShipClass) Count(t ComponentType) int {
	n := 0
	for _, p := range c.Parts {
		if p.Component == t {
			n += p.Count
		}
	}
	return n
}

// Set gives class c exactly n modules of type t, none if n is negative.
func (c *ShipClass) Set(t ComponentType, n int) {
	i := slices.IndexFunc(c.Parts, func(p Part) bool { return p.Component == t })
	c.Parts = slices.DeleteFunc(c.Parts, func(p Part) bool { return p.Component == t })
	if n > 0 {
		if i < 0 {
			i = len(c.Parts)
		}
		c.Parts = slices.Insert(c.Parts, i, Part{t, n})
	}
}

// hullPayload is the dry mass of other modules one hull carries, kg.
const hullPayload = 125 * tonne

// HullsNeeded returns how many hulls class c needs to carry its other
// modules.
func (w *World) HullsNeeded(c *ShipClass) int {
	load := c.Stats().DryMass - float64(c.Count(CompHull))*ShipComponents[CompHull].Mass
	return max(1, int(math.Ceil(load/hullPayload*w.Modifier(ModHullNeed)-1e-9)))
}

// automationNeeded returns how many automation modules class c needs to fly
// without a crew. They must cover their own mass too.
func (c *ShipClass) automationNeeded() int {
	a := &ShipComponents[CompAutomation]
	rest := c.Stats().DryMass - float64(c.Count(CompAutomation))*a.Mass
	return max(1, int(math.Ceil(rest/(a.Automates-a.Mass)-1e-9)))
}

// FitStructure sets the number of hulls class c needs and, if it has any
// automation, that of its automation modules. Either is left alone if its
// flag is false. Each adds to what the other needs, so it repeats until both
// fit.
func (w *World) FitStructure(c *ShipClass, hulls, automation bool) {
	for {
		h, a := c.Count(CompHull), c.Count(CompAutomation)
		if hulls {
			c.Set(CompHull, w.HullsNeeded(c))
		}
		if automation && a > 0 {
			c.Set(CompAutomation, c.automationNeeded())
		}
		if c.Count(CompHull) == h && c.Count(CompAutomation) == a {
			return
		}
	}
}

// crewDays is how long the supply stores of an optimal design feed its crew,
// days: as long as colony and passenger modules feed their people.
const crewDays = 730

// HasOptimal reports whether the rest of a design sets how many modules of
// type t it needs, see Optimize.
func HasOptimal(t ComponentType) bool {
	switch t {
	case CompHull, CompAutomation, CompQuarters, CompSupplies, CompRecycling, CompReactor, CompSolarReactor:
		return true
	}
	return false
}

// Optimize gives class c the fewest modules of type t that the rest of it
// needs: hulls and automation for its mass, berths, supplies or recycling for
// its crew, or reactors for the power that the other kind does not make, with
// solar ones at 1 AU from the Sun. Types without an optimum stay as they are.
// The hulls and automation modules follow if their flags are true, see
// FitStructure.
func (w *World) Optimize(c *ShipClass, t ComponentType, hulls, automation bool) {
	switch {
	case !HasOptimal(t):
		return
	case t == CompHull:
		hulls = true
	case t == CompAutomation:
		c.Set(t, 1)
		automation = true
	default:
		c.Set(t, 0)
	}
	for {
		w.FitStructure(c, hulls, automation)
		// More modules add mass, which can need more crew or power, so this
		// repeats until nothing is missing.
		st, m := c.Stats(), &ShipComponents[t]
		var missing, each float64
		switch t {
		case CompQuarters:
			missing, each = float64(st.Crew-st.Berths), float64(m.Berths)
		case CompSupplies: // modules that carry people have supplies for them
			missing, each = crewDays*float64(int64(st.Crew)-st.Recycles)-m.Supplies*float64(c.Count(t)), m.Supplies
		case CompRecycling:
			missing, each = float64(int64(st.Crew)-st.Recycles), float64(m.Recycles)
		case CompReactor, CompSolarReactor:
			use, nuclear, solar := w.Power(&st)
			missing, each = use-(nuclear+solar), m.Reactor*w.Modifier(ModReactor)+m.Solar*w.Modifier(ModSolar)
		}
		if missing <= 0 {
			return
		}
		c.Set(t, c.Count(t)+max(1, int(missing/each)))
	}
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

// freighter is the name of the starting class with cargo holds.
const freighter = "Carrack freighter"

// StartingClasses are the ship classes every game starts with. Those whose
// modules need unknown technologies are hidden until they are known. A test
// compares them with the table in docs/design/ships.md.
func StartingClasses() []ShipClass {
	return []ShipClass{
		{Name: "Pathfinder survey ship", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 1},
			{CompSurvey, 1}, {CompQuarters, 1}, {CompSupplies, 6}, {CompReactor, 1}}},
		{Name: "Ark colony ship", Parts: []Part{{CompHull, 103}, {CompThermalRocket, 8}, {CompTank, 130},
			{CompColony, 1}, {CompQuarters, 6}, {CompSupplies, 8}, {CompReactor, 2}}},
		{Name: "Wayfarer warp scout", Parts: []Part{{CompHull, 2}, {CompFusionDrive, 1}, {CompTank, 1},
			{CompWarpDrive, 1}, {CompWarpTank, 2}, {CompScoops, 1}, {CompSurvey, 1}, {CompRelay, 1},
			{CompQuarters, 1}, {CompSupplies, 8}, {CompReactor, 1}}},
		{Name: "Exodus warp colony ship", Parts: []Part{{CompHull, 88}, {CompFusionDrive, 8}, {CompTank, 12},
			{CompWarpDrive, 1}, {CompWarpTank, 6}, {CompScoops, 1}, {CompColony, 1}, {CompRelay, 1},
			{CompQuarters, 8}, {CompSupplies, 16}, {CompReactor, 3}}},
		{Name: "Caravel passenger liner", Parts: []Part{{CompHull, 63}, {CompThermalRocket, 6}, {CompTank, 80},
			{CompPassenger, 1}, {CompQuarters, 2}, {CompSupplies, 6}, {CompReactor, 2}}},
		{Name: "Sentinel frigate", Parts: []Part{{CompHull, 4}, {CompThermalRocket, 2}, {CompTank, 3},
			{CompInterceptors, 3}, {CompQuarters, 1}, {CompSupplies, 4}, {CompReactor, 1}}},
		{Name: "Lancer warp gunship", Parts: []Part{{CompHull, 4}, {CompFusionDrive, 2}, {CompTank, 1},
			{CompWarpDrive, 1}, {CompWarpTank, 2}, {CompScoops, 1}, {CompRelay, 1}, {CompCoilgun, 4}, {CompArmor, 3},
			{CompQuarters, 2}, {CompSupplies, 6}, {CompReactor, 3}}},
		{Name: "Legion warp troop ship", Parts: []Part{{CompHull, 6}, {CompFusionDrive, 2}, {CompTank, 2},
			{CompWarpDrive, 1}, {CompWarpTank, 2}, {CompScoops, 1}, {CompRelay, 1}, {CompTroopBay, 2},
			{CompQuarters, 1}, {CompSupplies, 2}, {CompReactor, 1}}},
		{Name: "Mason construction ship", Parts: []Part{{CompHull, 45}, {CompThermalRocket, 7}, {CompTank, 56},
			{CompConstruction, 1}, {CompQuarters, 11}, {CompSupplies, 529}, {CompReactor, 3}}},
		{Name: "Drover tug", Parts: []Part{{CompHull, 2}, {CompThermalRocket, 1}, {CompTank, 5},
			{CompTug, 1}, {CompQuarters, 1}, {CompSupplies, 9}, {CompSolarReactor, 1}}},
		{Name: "Goliath army transport", Parts: []Part{{CompHull, 1984}, {CompThermalRocket, 150}, {CompTank, 2200},
			{CompTroopBay, 1000}, {CompQuarters, 68}, {CompSupplies, 100}, {CompReactor, 54}}},
		{Name: freighter, Parts: []Part{{CompHull, 24}, {CompThermalRocket, 6}, {CompTank, 80},
			{CompCargo, 10}, {CompQuarters, 1}, {CompSupplies, 6}, {CompSolarReactor, 1}}},
	}
}
