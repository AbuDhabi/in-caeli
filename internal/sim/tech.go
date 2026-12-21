package sim

// Field is a research field.
type Field uint8

const (
	Physics Field = iota
	Engineering
	Computing
	Biology
	Society
	Military

	NumFields
)

var fieldNames = [NumFields]string{"physics", "engineering", "computing", "biology", "society", "military"}

func (f Field) String() string { return fieldNames[f] }

// SubAreas lists each field's sub-areas, shown as hints.
var SubAreas = [NumFields][]string{
	Physics:     {"energy", "propulsion", "sensors", "FTL"},
	Engineering: {"materials", "construction", "spacecraft", "habitats", "mining"},
	Computing:   {"automation", "AI", "networks", "cryptography"},
	Biology:     {"medicine", "agriculture", "genetics", "xenobiology", "terraforming"},
	Society:     {"administration", "propaganda", "policing", "economics", "culture"},
	Military:    {"weapons", "armor", "defenses", "doctrine"},
}

// TechID identifies a technology. It is the index in Techs.
type TechID int32

// EffectKind is what an effect does.
type EffectKind uint8

const (
	UnlockFacility  EffectKind = iota // Facility can be built
	UnlockComponent                   // ship component Name (used from M5)
	UnlockPolicy                      // policy Name (used from M6)
	UnlockAction                      // action Name
	Modify                            // Modifier gets +Value (a share: 0.1 is +10%)
)

// Modifier is a named number that technologies raise.
type Modifier uint8

const (
	ModMining        Modifier = iota // mine output
	ModFarming                       // farm output
	ModIndustry                      // refinery and factory output
	ModPower                         // power plant output
	ModConstruction                  // construction yard capacity
	ModResearch                      // research points
	ModGravityStrain                 // how much gravity away from 1 g strains health

	NumModifiers
)

var modifierNames = [NumModifiers]string{"mining output", "farm output", "industry output",
	"power output", "construction capacity", "research", "gravity strain"}

func (m Modifier) String() string { return modifierNames[m] }

// Effect is one effect of a technology.
type Effect struct {
	Kind     EffectKind
	Facility FacilityType // UnlockFacility
	Name     string       // UnlockComponent, UnlockPolicy, UnlockAction
	Modifier Modifier     // Modify
	Value    float64      // Modify
}

// Tech is a technology. See docs/design/technology.md.
type Tech struct {
	ID       TechID
	Name     string
	Field    Field
	SubArea  string   // one of SubAreas[Field]
	Core     bool     // guaranteed when eligible
	Weight   float64  // relative chance in the draw; 0 means 1
	Requires []TechID // all must be known
	Effects  []Effect
	Text     string // one or two sentences for the event log
}

func facility(t FacilityType) Effect      { return Effect{Kind: UnlockFacility, Facility: t} }
func component(n string) Effect           { return Effect{Kind: UnlockComponent, Name: n} }
func policy(n string) Effect              { return Effect{Kind: UnlockPolicy, Name: n} }
func action(n string) Effect              { return Effect{Kind: UnlockAction, Name: n} }
func modify(m Modifier, v float64) Effect { return Effect{Kind: Modify, Modifier: m, Value: v} }

// Technology IDs. The order is the order of Techs.
const (
	TechEntanglementRelay TechID = iota
	TechFusionReactor
	TechFusionDrive
	TechMetricEngineering
	TechWarpDrive
	TechGasGiantHarvesting
	TechRelayBandwidth
	TechCompactRelays
	TechSurveyTelescopes
	TechSuperconductors
	TechAntimatterCatalysis

	TechOrbitalAssembly
	TechLifeSupport
	TechAutomatedMining
	TechModularConstruction
	TechCarbonNanotubes
	TechSpaceElevator
	TechAsteroidCapture
	TechMetallicHydrogen
	TechSpinHabitats
	TechDeepDrilling

	TechIndustrialRobotics
	TechPlanetaryNetworks
	TechMachineLearning
	TechAutonomousProbes
	TechQuantumCryptography
	TechLogisticsOptimization
	TechStrongAI
	TechSelfReplicators
	TechExocortex
	TechPredictiveMaintenance

	TechVerticalFarming
	TechGeneTherapy
	TechSyntheticPhotosynthesis
	TechXenobiology
	TechCryoSuspension
	TechArtificialWombs
	TechTailoredCrops
	TechAtmosphericProcessors
	TechLongevity
	TechBiomining

	TechPlanetaryAdministration
	TechMediaAnalytics
	TechPredictivePolicing
	TechPlannedEconomy
	TechUniversalEducation
	TechBehavioralEconomics
	TechMemeticEngineering
	TechFederalCharter
	TechSurveillanceState
	TechCulturalPreservation

	TechKineticInterceptors
	TechMilitaryDoctrine
	TechCompositeArmor
	TechCoilguns
	TechLasers
	TechWhippleShielding
	TechShapedCharges
	TechElectronicWarfare
	TechMarineCorps

	TechGravityAdaptation

	NumTechs
)

// Techs is the technology table, indexed by TechID.
var Techs = [NumTechs]Tech{
	{ID: TechEntanglementRelay, Name: "entanglement relay", Field: Physics, SubArea: "FTL", Core: true,
		Effects: []Effect{action("FTL communication"), component("entanglement relay"), facility(RelayStation)},
		Text:    "Stable entangled particle pairs carry information instantly between paired relay stations."},
	{ID: TechFusionReactor, Name: "fusion reactor", Field: Physics, SubArea: "energy", Core: true,
		Effects: []Effect{modify(ModPower, 0.25), component("fusion reactor"), action("nuclear plants burn no fissiles")},
		Text:    "Magnetic confinement finally breaks even at commercial scale. Power plants produce 25% more, and nuclear plants run on fusion fuel instead of fissiles."},
	{ID: TechFusionDrive, Name: "fusion drive", Field: Physics, SubArea: "propulsion", Core: true,
		Requires: []TechID{TechFusionReactor}, Effects: []Effect{component("fusion drive")},
		Text: "A fusion plasma exhaust gives ships high thrust and high exhaust velocity."},
	{ID: TechMetricEngineering, Name: "spacetime metric engineering", Field: Physics, SubArea: "FTL", Core: true,
		Requires: []TechID{TechEntanglementRelay}, Effects: []Effect{component("gravimetric sensor")},
		Text: "Entanglement experiments reveal how to shape the local metric of spacetime."},
	{ID: TechWarpDrive, Name: "warp drive", Field: Physics, SubArea: "FTL", Core: true,
		Requires: []TechID{TechEntanglementRelay, TechFusionDrive, TechMetricEngineering},
		Effects:  []Effect{component("warp drive"), component("warp fuel tank")},
		Text:     "The drive compresses spacetime ahead of a ship and expands it behind. Ships can leave the home system."},
	{ID: TechGasGiantHarvesting, Name: "gas giant harvesting", Field: Physics, SubArea: "energy", Core: true,
		Requires: []TechID{TechFusionReactor},
		Effects:  []Effect{action("gas giant skimming"), component("helium-3 skimmer"), component("propellant refinery")},
		Text:     "Scoops in the upper atmospheres of gas and ice giants collect helium-3 for fusion fuel and volatiles that ships refine into propellant."},
	{ID: TechRelayBandwidth, Name: "multiplexed entanglement", Field: Physics, SubArea: "FTL",
		Requires: []TechID{TechEntanglementRelay}, Effects: []Effect{component("high-bandwidth relay")},
		Text: "One relay pair serves many ships and colonies at once."},
	{ID: TechCompactRelays, Name: "compact relays", Field: Physics, SubArea: "FTL",
		Requires: []TechID{TechEntanglementRelay}, Effects: []Effect{component("compact relay")},
		Text: "Relays small enough for probes and small ships."},
	{ID: TechSurveyTelescopes, Name: "interferometric telescopes", Field: Physics, SubArea: "sensors", Weight: 1.5,
		Effects: []Effect{component("survey telescope")},
		Text:    "Linked telescopes resolve planets around nearby stars."},
	{ID: TechSuperconductors, Name: "room-temperature superconductors", Field: Physics, SubArea: "energy", Weight: 0.7,
		Effects: []Effect{modify(ModPower, 0.15), modify(ModIndustry, 0.05)},
		Text:    "Lossless power lines and cheap strong magnets. Power output +15%, industry +5%."},
	{ID: TechAntimatterCatalysis, Name: "antimatter catalysis", Field: Physics, SubArea: "energy", Weight: 0.4,
		Requires: []TechID{TechFusionReactor}, Effects: []Effect{modify(ModPower, 0.3)},
		Text: "Traces of antimatter ignite fusion in small reactors. Power output +30%. Containment failures are catastrophic."},

	{ID: TechOrbitalAssembly, Name: "orbital assembly", Field: Engineering, SubArea: "spacecraft", Core: true,
		Effects: []Effect{facility(Shipyard)},
		Text:    "Robotic yards in orbit build large spacecraft. Shipyards can be built."},
	{ID: TechLifeSupport, Name: "closed-loop life support", Field: Engineering, SubArea: "habitats", Core: true,
		Effects: []Effect{facility(HabitatModule)},
		Text:    "Air, water and food recycled for years without resupply. Habitat modules can be built."},
	{ID: TechAutomatedMining, Name: "automated mining", Field: Engineering, SubArea: "mining", Core: true,
		Effects: []Effect{modify(ModMining, 0.2)},
		Text:    "Autonomous haulers and drills run around the clock. Mining output +20%."},
	{ID: TechModularConstruction, Name: "modular construction", Field: Engineering, SubArea: "construction", Core: true,
		Effects: []Effect{modify(ModConstruction, 0.25)},
		Text:    "Standard prefabricated modules speed up every project. Construction capacity +25%."},
	{ID: TechCarbonNanotubes, Name: "carbon nanotube production", Field: Engineering, SubArea: "materials",
		Effects: []Effect{modify(ModIndustry, 0.1)},
		Text:    "Bulk nanotube fibers make lighter, stronger parts. Industry output +10%."},
	{ID: TechSpaceElevator, Name: "space elevator", Field: Engineering, SubArea: "construction", Weight: 0.6,
		Requires: []TechID{TechCarbonNanotubes}, Effects: []Effect{modify(ModConstruction, 0.15)},
		Text: "A tether to geostationary orbit makes lifting cargo cheap. Construction capacity +15%."},
	{ID: TechAsteroidCapture, Name: "asteroid capture", Field: Engineering, SubArea: "mining",
		Requires: []TechID{TechAutomatedMining}, Effects: []Effect{action("asteroid capture")},
		Text: "Small asteroids can be pushed into convenient orbits for mining."},
	{ID: TechMetallicHydrogen, Name: "metastable metallic hydrogen", Field: Engineering, SubArea: "materials", Weight: 0.5,
		Effects: []Effect{component("metallic hydrogen tank")},
		Text:    "Hydrogen squeezed into a metal that stays solid at low pressure stores energy densely."},
	{ID: TechSpinHabitats, Name: "rotating habitats", Field: Engineering, SubArea: "habitats",
		Requires: []TechID{TechLifeSupport}, Effects: []Effect{component("spin habitat ring")},
		Text: "Rotating rings give stations and ships artificial gravity."},
	{ID: TechDeepDrilling, Name: "deep crust drilling", Field: Engineering, SubArea: "mining",
		Requires: []TechID{TechAutomatedMining}, Effects: []Effect{modify(ModMining, 0.15)},
		Text: "Boreholes reach ores tens of kilometers down. Mining output +15%."},

	{ID: TechIndustrialRobotics, Name: "industrial robotics", Field: Computing, SubArea: "automation", Core: true,
		Effects: []Effect{modify(ModIndustry, 0.15)},
		Text:    "General-purpose robots work every factory line. Industry output +15%."},
	{ID: TechPlanetaryNetworks, Name: "planetary data networks", Field: Computing, SubArea: "networks", Core: true,
		Effects: []Effect{modify(ModResearch, 0.1)},
		Text:    "Every lab shares data with every other in real time. Research +10%."},
	{ID: TechMachineLearning, Name: "scientific machine learning", Field: Computing, SubArea: "AI", Core: true,
		Requires: []TechID{TechPlanetaryNetworks}, Effects: []Effect{modify(ModResearch, 0.1)},
		Text: "Models propose experiments and find patterns in results. Research +10%."},
	{ID: TechAutonomousProbes, Name: "autonomous probes", Field: Computing, SubArea: "automation",
		Requires: []TechID{TechIndustrialRobotics}, Effects: []Effect{component("autonomous probe core")},
		Text: "Probes that plan their own surveys without waiting for orders."},
	{ID: TechQuantumCryptography, Name: "quantum cryptography", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("secure communications")},
		Text:    "Eavesdropping on quantum links is detectable. Government traffic can be kept secret."},
	{ID: TechLogisticsOptimization, Name: "logistics optimization", Field: Computing, SubArea: "automation",
		Effects: []Effect{action("automated logistics planning"), modify(ModIndustry, 0.05)},
		Text:    "Supply chains plan themselves. Industry output +5%."},
	{ID: TechStrongAI, Name: "strong AI", Field: Computing, SubArea: "AI", Weight: 0.3,
		Requires: []TechID{TechMachineLearning}, Effects: []Effect{modify(ModResearch, 0.3)},
		Text: "Minds that think as well as people, and faster. Research +30%. Their goals may not stay ours."},
	{ID: TechSelfReplicators, Name: "self-replicating machines", Field: Computing, SubArea: "automation", Weight: 0.3,
		Requires: []TechID{TechIndustrialRobotics}, Effects: []Effect{modify(ModIndustry, 0.3)},
		Text: "Factories that build copies of themselves. Industry output +30%. Runaway replication is a real risk."},
	{ID: TechExocortex, Name: "exocortex implants", Field: Computing, SubArea: "networks", Weight: 0.6,
		Requires: []TechID{TechPlanetaryNetworks}, Effects: []Effect{modify(ModResearch, 0.1)},
		Text: "Neural implants link researchers to shared memory. Research +10%."},
	{ID: TechPredictiveMaintenance, Name: "predictive maintenance", Field: Computing, SubArea: "automation",
		Requires: []TechID{TechIndustrialRobotics}, Effects: []Effect{modify(ModPower, 0.05), modify(ModMining, 0.05)},
		Text: "Machines report wear before they fail. Power and mining output +5%."},

	{ID: TechVerticalFarming, Name: "vertical farming", Field: Biology, SubArea: "agriculture", Core: true,
		Effects: []Effect{modify(ModFarming, 0.2)},
		Text:    "Stacked, lit, climate-controlled farms. Farm output +20%."},
	{ID: TechGeneTherapy, Name: "gene therapy", Field: Biology, SubArea: "medicine", Core: true,
		Effects: []Effect{policy("public gene therapy")},
		Text:    "Inherited diseases can be cured. A health policy becomes available."},
	{ID: TechSyntheticPhotosynthesis, Name: "synthetic photosynthesis", Field: Biology, SubArea: "agriculture", Core: true,
		Requires: []TechID{TechVerticalFarming}, Effects: []Effect{modify(ModFarming, 0.25)},
		Text: "Engineered catalysts turn light, water and carbon dioxide into sugar. Farm output +25%."},
	{ID: TechXenobiology, Name: "xenobiology", Field: Biology, SubArea: "xenobiology",
		Effects: []Effect{action("study alien biospheres")},
		Text:    "Methods for studying life that does not share our chemistry."},
	{ID: TechCryoSuspension, Name: "cryogenic suspension", Field: Biology, SubArea: "medicine", Weight: 0.7,
		Effects: []Effect{component("cryo berths")},
		Text:    "People can sleep through long voyages."},
	{ID: TechArtificialWombs, Name: "artificial wombs", Field: Biology, SubArea: "genetics", Weight: 0.7,
		Requires: []TechID{TechGeneTherapy}, Effects: []Effect{policy("artificial wombs")},
		Text: "Children can be grown outside the body. A population policy becomes available."},
	{ID: TechTailoredCrops, Name: "tailored crops", Field: Biology, SubArea: "agriculture",
		Requires: []TechID{TechVerticalFarming}, Effects: []Effect{modify(ModFarming, 0.15)},
		Text: "Crops designed for each colony's light and soil. Farm output +15%."},
	{ID: TechAtmosphericProcessors, Name: "atmospheric processors", Field: Biology, SubArea: "terraforming", Weight: 0.5,
		Effects: []Effect{action("atmospheric processing"), facility(Terraformer)},
		Text:    "Microbial and chemical plants slowly change a world's air."},
	{ID: TechLongevity, Name: "longevity treatments", Field: Biology, SubArea: "medicine",
		Requires: []TechID{TechGeneTherapy}, Effects: []Effect{policy("longevity treatments")},
		Text: "Aging slows. Who gets the treatment becomes a political question."},
	{ID: TechBiomining, Name: "biomining", Field: Biology, SubArea: "genetics",
		Effects: []Effect{modify(ModMining, 0.1)},
		Text:    "Engineered microbes leach metals from low-grade ore. Mining output +10%."},

	{ID: TechPlanetaryAdministration, Name: "planetary administration", Field: Society, SubArea: "administration", Core: true,
		Effects: []Effect{policy("colonial charters")},
		Text:    "Rules for governing settlements beyond the home world."},
	{ID: TechMediaAnalytics, Name: "mass media analytics", Field: Society, SubArea: "propaganda", Core: true,
		Effects: []Effect{policy("state media")},
		Text:    "Public opinion can be measured, and shaped, in real time."},
	{ID: TechPredictivePolicing, Name: "predictive policing", Field: Society, SubArea: "policing", Core: true,
		Effects: []Effect{policy("predictive policing")},
		Text:    "Unrest can be forecast before it starts."},
	{ID: TechPlannedEconomy, Name: "computational planning", Field: Society, SubArea: "economics",
		Effects: []Effect{policy("five-year plans"), modify(ModIndustry, 0.05)},
		Text:    "Central plans that actually add up. Industry output +5%."},
	{ID: TechUniversalEducation, Name: "universal higher education", Field: Society, SubArea: "culture",
		Effects: []Effect{modify(ModResearch, 0.1)},
		Text:    "Free university for everyone. Research +10%."},
	{ID: TechBehavioralEconomics, Name: "behavioral economics", Field: Society, SubArea: "economics",
		Effects: []Effect{policy("nudge units")},
		Text:    "Policies that work with human habits instead of against them."},
	{ID: TechMemeticEngineering, Name: "memetic engineering", Field: Society, SubArea: "propaganda", Weight: 0.5,
		Requires: []TechID{TechMediaAnalytics}, Effects: []Effect{policy("memetic campaigns")},
		Text: "Ideas designed to spread. Useful, and dangerous in the wrong hands."},
	{ID: TechFederalCharter, Name: "federal charter", Field: Society, SubArea: "administration",
		Requires: []TechID{TechPlanetaryAdministration}, Effects: []Effect{policy("federation")},
		Text: "Colonies can share power with the capital instead of obeying it."},
	{ID: TechSurveillanceState, Name: "total surveillance", Field: Society, SubArea: "policing", Weight: 0.7,
		Requires: []TechID{TechPredictivePolicing}, Effects: []Effect{policy("total surveillance")},
		Text: "Every camera, every message, every purchase, in one database."},
	{ID: TechCulturalPreservation, Name: "cultural preservation", Field: Society, SubArea: "culture",
		Effects: []Effect{policy("heritage programs")},
		Text:    "Colonies keep the home world's culture alive, or build their own."},

	{ID: TechKineticInterceptors, Name: "kinetic interceptors", Field: Military, SubArea: "defenses", Core: true,
		Effects: []Effect{facility(Defense), component("kinetic interceptor")},
		Text:    "Missiles that destroy targets by impact. Defense installations can be built."},
	{ID: TechMilitaryDoctrine, Name: "space warfare doctrine", Field: Military, SubArea: "doctrine", Core: true,
		Effects: []Effect{policy("standing navy"), component("troop bay")},
		Text:    "How to fight where light lag and orbits rule. A navy policy becomes available."},
	{ID: TechCompositeArmor, Name: "composite armor", Field: Military, SubArea: "armor", Core: true,
		Effects: []Effect{component("composite armor")},
		Text:    "Layered ceramics and fibers stop fragments and lasers."},
	{ID: TechCoilguns, Name: "coilguns", Field: Military, SubArea: "weapons",
		Requires: []TechID{TechKineticInterceptors}, Effects: []Effect{component("coilgun")},
		Text: "Magnetic coils throw slugs at kilometers per second."},
	{ID: TechLasers, Name: "high-energy lasers", Field: Military, SubArea: "weapons",
		Requires: []TechID{TechFusionReactor}, Effects: []Effect{component("laser battery")},
		Text: "Megawatt lasers burn targets at light speed."},
	{ID: TechWhippleShielding, Name: "Whipple shielding", Field: Military, SubArea: "armor",
		Effects: []Effect{component("Whipple shield")},
		Text:    "Thin spaced layers vaporize debris before it reaches the hull."},
	{ID: TechShapedCharges, Name: "nuclear shaped charges", Field: Military, SubArea: "weapons", Weight: 0.5,
		Requires: []TechID{TechKineticInterceptors}, Effects: []Effect{component("nuclear shaped charge")},
		Text: "Nuclear explosions focused into narrow jets of plasma."},
	{ID: TechElectronicWarfare, Name: "electronic warfare", Field: Military, SubArea: "doctrine",
		Requires: []TechID{TechPlanetaryNetworks}, Effects: []Effect{component("ECM suite")},
		Text: "Jamming and spoofing sensors and links."},
	{ID: TechMarineCorps, Name: "boarding doctrine", Field: Military, SubArea: "doctrine",
		Requires: []TechID{TechMilitaryDoctrine}, Effects: []Effect{policy("marine corps")},
		Text: "Troops trained to seize stations and ships."},

	{ID: TechGravityAdaptation, Name: "gravity adaptation", Field: Biology, SubArea: "medicine",
		Requires: []TechID{TechGeneTherapy}, Effects: []Effect{modify(ModGravityStrain, -0.5)},
		Text: "Loading exercise, bone drugs and gene therapy keep bodies sound in low and high gravity. Gravity strain -50%."},
}
