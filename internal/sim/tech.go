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
	Core     bool     // always unlocked; first in its field's line
	Requires []TechID // come earlier in Lines; shown in the tooltip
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

	// Added with missable technologies; appended so saves keep their IDs.
	TechPerovskiteSolar
	TechLaserSails
	TechNeutrinoDetectors
	TechTunedWarpCoils
	TechGravitationalWaves
	TechPulsedFusion
	TechLongCoherence
	TechAneutronicFusion
	TechShapedFieldWarp
	TechSolarGravitationalLens
	TechMagneticNozzles
	TechLatticeWarp
	TechAntimatterDrive
	TechCasimirStorage

	TechRegolithSintering
	TechOrbitalPrinting
	TechInflatableHabitats
	TechMassDrivers
	TechGrapheneLaminates
	TechKilometerTrusses
	TechAsteroidHollowing
	TechPlasmaOreSeparation
	TechSelfHealingAlloys
	TechArcologies
	TechSkyhooks
	TechOrbitalRings
	TechSolarFurnaces
	TechONeillCylinders
	TechDiamondoid

	TechDigitalTwins
	TechDelayTolerantNetworking
	TechNeuromorphic
	TechSwarmRobotics
	TechHomomorphicEncryption
	TechQuantumComputing
	TechRobotScientists
	TechZeroKnowledge
	TechMolecularAssemblers
	TechQuantumInternet
	TechSwarmIntelligence
	TechBrainEmulation
	TechAlgorithmicAdministration
	TechCryptanalysis
	TechReversibleComputing

	TechPrecisionFermentation
	TechGeneDrives
	TechCulturedMeat
	TechRadioprotectiveGenes
	TechPrintedOrgans
	TechXenoproteins
	TechPioneerMicrobes
	TechNeuralRegeneration
	TechXenopharmacology
	TechSoilEcosystems
	TechPantropy
	TechBiosphereDesign
	TechAlienSymbiosis
	TechNegligibleSenescence

	TechDigitalGovernment
	TechCitizensAssemblies
	TechBasicIncome
	TechRestorativeJustice
	TechPredictionMarkets
	TechInterstellarLaw
	TechFrontierMythology
	TechSocialCredit
	TechNarrativeWarfare
	TechCharteredCompanies
	TechLiquidDemocracy
	TechXenosociology
	TechNeuralPrivacy
	TechPostScarcity
	TechCenturyPlanning

	TechPointDefense
	TechMinefields
	TechRailguns
	TechReactiveArmor
	TechDropletRadiators
	TechDistributedCommand
	TechKineticBombardment
	TechGroundLasers
	TechParticleBeams
	TechBoronNitrideArmor
	TechDeterrence
	TechXRayLasers
	TechOrbitalFortresses
	TechPlasmaMagnetospheres
	TechRelativisticWeapons
	TechTotalMobilization

	NumTechs
)

// Lines lists each field's technologies in order of advancement: cores
// first. Each breakthrough in a field takes the first technology of its line
// that is neither known nor missed. See docs/design/technology.md.
var Lines = [NumFields][]TechID{
	Physics: {TechEntanglementRelay, TechFusionReactor, TechFusionDrive, TechMetricEngineering, TechWarpDrive,
		TechGasGiantHarvesting, TechSurveyTelescopes, TechPerovskiteSolar, TechRelayBandwidth, TechCompactRelays,
		TechLaserSails, TechNeutrinoDetectors, TechTunedWarpCoils, TechSuperconductors, TechGravitationalWaves,
		TechPulsedFusion, TechLongCoherence, TechAneutronicFusion, TechShapedFieldWarp, TechSolarGravitationalLens,
		TechAntimatterCatalysis, TechMagneticNozzles, TechLatticeWarp, TechAntimatterDrive, TechCasimirStorage},
	Engineering: {TechOrbitalAssembly, TechLifeSupport, TechAutomatedMining, TechModularConstruction,
		TechCarbonNanotubes, TechSpinHabitats, TechAsteroidCapture, TechRegolithSintering, TechDeepDrilling,
		TechOrbitalPrinting, TechSpaceElevator, TechInflatableHabitats, TechMetallicHydrogen, TechMassDrivers,
		TechGrapheneLaminates, TechKilometerTrusses, TechAsteroidHollowing, TechPlasmaOreSeparation,
		TechSelfHealingAlloys, TechArcologies, TechSkyhooks, TechOrbitalRings, TechSolarFurnaces,
		TechONeillCylinders, TechDiamondoid},
	Computing: {TechIndustrialRobotics, TechPlanetaryNetworks, TechMachineLearning, TechAutonomousProbes,
		TechLogisticsOptimization, TechQuantumCryptography, TechPredictiveMaintenance, TechDigitalTwins,
		TechDelayTolerantNetworking, TechNeuromorphic, TechSwarmRobotics, TechHomomorphicEncryption, TechExocortex,
		TechQuantumComputing, TechRobotScientists, TechZeroKnowledge, TechMolecularAssemblers, TechQuantumInternet,
		TechStrongAI, TechSelfReplicators, TechSwarmIntelligence, TechBrainEmulation, TechAlgorithmicAdministration,
		TechCryptanalysis, TechReversibleComputing},
	Biology: {TechVerticalFarming, TechGeneTherapy, TechSyntheticPhotosynthesis, TechXenobiology, TechTailoredCrops,
		TechGravityAdaptation, TechBiomining, TechCryoSuspension, TechPrecisionFermentation, TechGeneDrives,
		TechLongevity, TechArtificialWombs, TechAtmosphericProcessors, TechCulturedMeat, TechRadioprotectiveGenes,
		TechPrintedOrgans, TechXenoproteins, TechPioneerMicrobes, TechNeuralRegeneration, TechXenopharmacology,
		TechSoilEcosystems, TechPantropy, TechBiosphereDesign, TechAlienSymbiosis, TechNegligibleSenescence},
	Society: {TechPlanetaryAdministration, TechMediaAnalytics, TechPredictivePolicing, TechPlannedEconomy,
		TechUniversalEducation, TechBehavioralEconomics, TechFederalCharter, TechCulturalPreservation,
		TechDigitalGovernment, TechCitizensAssemblies, TechMemeticEngineering, TechSurveillanceState,
		TechBasicIncome, TechRestorativeJustice, TechPredictionMarkets, TechInterstellarLaw, TechFrontierMythology,
		TechSocialCredit, TechNarrativeWarfare, TechCharteredCompanies, TechLiquidDemocracy, TechXenosociology,
		TechNeuralPrivacy, TechPostScarcity, TechCenturyPlanning},
	Military: {TechKineticInterceptors, TechMilitaryDoctrine, TechCompositeArmor, TechCoilguns, TechLasers,
		TechWhippleShielding, TechMarineCorps, TechElectronicWarfare, TechPointDefense, TechMinefields,
		TechShapedCharges, TechRailguns, TechReactiveArmor, TechDropletRadiators, TechDistributedCommand,
		TechKineticBombardment, TechGroundLasers, TechParticleBeams, TechBoronNitrideArmor, TechDeterrence,
		TechXRayLasers, TechOrbitalFortresses, TechPlasmaMagnetospheres, TechRelativisticWeapons,
		TechTotalMobilization},
}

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
	{ID: TechSurveyTelescopes, Name: "interferometric telescopes", Field: Physics, SubArea: "sensors",
		Effects: []Effect{component("survey telescope")},
		Text:    "Linked telescopes resolve planets around nearby stars."},
	{ID: TechSuperconductors, Name: "room-temperature superconductors", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModPower, 0.15), modify(ModIndustry, 0.05)},
		Text:    "Lossless power lines and cheap strong magnets. Power output +15%, industry +5%."},
	{ID: TechAntimatterCatalysis, Name: "antimatter catalysis", Field: Physics, SubArea: "energy",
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
	{ID: TechSpaceElevator, Name: "space elevator", Field: Engineering, SubArea: "construction",
		Requires: []TechID{TechCarbonNanotubes}, Effects: []Effect{modify(ModConstruction, 0.15)},
		Text: "A tether to geostationary orbit makes lifting cargo cheap. Construction capacity +15%."},
	{ID: TechAsteroidCapture, Name: "asteroid capture", Field: Engineering, SubArea: "mining",
		Requires: []TechID{TechAutomatedMining}, Effects: []Effect{action("asteroid capture")},
		Text: "Small asteroids can be pushed into convenient orbits for mining."},
	{ID: TechMetallicHydrogen, Name: "metastable metallic hydrogen", Field: Engineering, SubArea: "materials",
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
	{ID: TechStrongAI, Name: "strong AI", Field: Computing, SubArea: "AI",
		Requires: []TechID{TechMachineLearning}, Effects: []Effect{modify(ModResearch, 0.3)},
		Text: "Minds that think as well as people, and faster. Research +30%. Their goals may not stay ours."},
	{ID: TechSelfReplicators, Name: "self-replicating machines", Field: Computing, SubArea: "automation",
		Requires: []TechID{TechIndustrialRobotics}, Effects: []Effect{modify(ModIndustry, 0.3)},
		Text: "Factories that build copies of themselves. Industry output +30%. Runaway replication is a real risk."},
	{ID: TechExocortex, Name: "exocortex implants", Field: Computing, SubArea: "networks",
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
	{ID: TechCryoSuspension, Name: "cryogenic suspension", Field: Biology, SubArea: "medicine",
		Effects: []Effect{component("cryo berths")},
		Text:    "People can sleep through long voyages."},
	{ID: TechArtificialWombs, Name: "artificial wombs", Field: Biology, SubArea: "genetics",
		Requires: []TechID{TechGeneTherapy}, Effects: []Effect{policy("artificial wombs")},
		Text: "Children can be grown outside the body. A population policy becomes available."},
	{ID: TechTailoredCrops, Name: "tailored crops", Field: Biology, SubArea: "agriculture",
		Requires: []TechID{TechVerticalFarming}, Effects: []Effect{modify(ModFarming, 0.15)},
		Text: "Crops designed for each colony's light and soil. Farm output +15%."},
	{ID: TechAtmosphericProcessors, Name: "atmospheric processors", Field: Biology, SubArea: "terraforming",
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
	{ID: TechMemeticEngineering, Name: "memetic engineering", Field: Society, SubArea: "propaganda",
		Requires: []TechID{TechMediaAnalytics}, Effects: []Effect{policy("memetic campaigns")},
		Text: "Ideas designed to spread. Useful, and dangerous in the wrong hands."},
	{ID: TechFederalCharter, Name: "federal charter", Field: Society, SubArea: "administration",
		Requires: []TechID{TechPlanetaryAdministration}, Effects: []Effect{policy("federation")},
		Text: "Colonies can share power with the capital instead of obeying it."},
	{ID: TechSurveillanceState, Name: "total surveillance", Field: Society, SubArea: "policing",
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
	{ID: TechShapedCharges, Name: "nuclear shaped charges", Field: Military, SubArea: "weapons",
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

	{ID: TechPerovskiteSolar, Name: "perovskite solar cells", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModPower, 0.1)},
		Text:    "Cheap printed cells stacked on silicon catch more of the spectrum. Power output +10%."},
	{ID: TechLaserSails, Name: "laser sails", Field: Physics, SubArea: "propulsion",
		Effects: []Effect{component("laser sail")},
		Text:    "Light sails pushed by banks of lasers carry small probes fast without fuel."},
	{ID: TechNeutrinoDetectors, Name: "neutrino detectors", Field: Physics, SubArea: "sensors",
		Effects: []Effect{component("neutrino detector")},
		Text:    "Detectors that catch the neutrinos of distant reactors and stars, through anything in the way."},
	{ID: TechTunedWarpCoils, Name: "tuned warp coils", Field: Physics, SubArea: "FTL",
		Requires: []TechID{TechWarpDrive}, Effects: []Effect{component("tuned warp drive")},
		Text: "Coils tuned to the drive's resonance compress spacetime harder. Tuned warp drives fly 0.15 light-years a day."},
	{ID: TechGravitationalWaves, Name: "gravitational wave astronomy", Field: Physics, SubArea: "sensors",
		Effects: []Effect{component("gravitational wave array")},
		Text:    "Space interferometers hear merging stars and compact objects across the galaxy."},
	{ID: TechPulsedFusion, Name: "pulsed fusion propulsion", Field: Physics, SubArea: "propulsion",
		Requires: []TechID{TechFusionDrive}, Effects: []Effect{component("pulsed fusion drive")},
		Text: "Fuel pellets imploded by lasers, one after another, push a ship harder than steady plasma."},
	{ID: TechLongCoherence, Name: "long-coherence entanglement", Field: Physics, SubArea: "FTL",
		Requires: []TechID{TechEntanglementRelay}, Effects: []Effect{component("long-coherence relay")},
		Text: "Entangled pairs that stay linked for years need less upkeep."},
	{ID: TechAneutronicFusion, Name: "aneutronic fusion", Field: Physics, SubArea: "energy",
		Requires: []TechID{TechFusionReactor}, Effects: []Effect{modify(ModPower, 0.15)},
		Text: "Proton-boron fusion makes almost no neutrons and turns straight into electricity. Power output +15%."},
	{ID: TechShapedFieldWarp, Name: "shaped-field warp drive", Field: Physics, SubArea: "FTL",
		Requires: []TechID{TechTunedWarpCoils}, Effects: []Effect{component("shaped-field warp drive")},
		Text: "A thinner, better-shaped warp bubble costs less energy for the same distortion. Shaped-field warp drives fly 0.25 light-years a day."},
	{ID: TechSolarGravitationalLens, Name: "solar gravitational lens", Field: Physics, SubArea: "sensors",
		Effects: []Effect{component("gravitational lens probe")},
		Text:    "A telescope 550 AU out uses the Sun's gravity as a lens and maps planets of other stars."},
	{ID: TechMagneticNozzles, Name: "magnetic nozzles", Field: Physics, SubArea: "propulsion",
		Effects: []Effect{component("magnetic nozzle")},
		Text:    "Magnetic fields instead of walls shape the exhaust of plasma drives."},
	{ID: TechLatticeWarp, Name: "lattice warp fields", Field: Physics, SubArea: "FTL",
		Requires: []TechID{TechShapedFieldWarp}, Effects: []Effect{component("lattice warp drive")},
		Text: "Many small warp cells in a lattice act as one large bubble. Lattice warp drives fly 0.4 light-years a day."},
	{ID: TechAntimatterDrive, Name: "antimatter drive", Field: Physics, SubArea: "propulsion",
		Requires: []TechID{TechAntimatterCatalysis}, Effects: []Effect{component("antimatter drive")},
		Text: "Annihilation heats propellant to extreme speeds. One containment failure destroys the ship."},
	{ID: TechCasimirStorage, Name: "Casimir cavity storage", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModPower, 0.1)},
		Text:    "Nanoscale cavities store energy in vacuum forces, smoothing every grid. Power output +10%."},

	{ID: TechRegolithSintering, Name: "regolith sintering", Field: Engineering, SubArea: "construction",
		Effects: []Effect{modify(ModConstruction, 0.1)},
		Text:    "Microwaves fuse local dust into bricks and slabs. Construction capacity +10%."},
	{ID: TechOrbitalPrinting, Name: "in-orbit additive manufacturing", Field: Engineering, SubArea: "spacecraft",
		Requires: []TechID{TechOrbitalAssembly}, Effects: []Effect{component("printed hull frame")},
		Text: "Hull structures printed in orbit, too large and thin to survive a launch."},
	{ID: TechInflatableHabitats, Name: "inflatable habitats", Field: Engineering, SubArea: "habitats",
		Requires: []TechID{TechLifeSupport}, Effects: []Effect{component("inflatable habitat")},
		Text: "Layered fabric modules launch folded and open into large living space."},
	{ID: TechMassDrivers, Name: "lunar mass drivers", Field: Engineering, SubArea: "mining",
		Effects: []Effect{modify(ModMining, 0.1)},
		Text:    "Electromagnetic rails throw ore off airless worlds without rockets. Mining output +10%."},
	{ID: TechGrapheneLaminates, Name: "graphene laminates", Field: Engineering, SubArea: "materials",
		Requires: []TechID{TechCarbonNanotubes}, Effects: []Effect{modify(ModIndustry, 0.1)},
		Text: "Sheets of carbon one atom thick, stacked into light, strong, conductive parts. Industry output +10%."},
	{ID: TechKilometerTrusses, Name: "kilometer-scale trusses", Field: Engineering, SubArea: "spacecraft",
		Requires: []TechID{TechOrbitalPrinting}, Effects: []Effect{component("heavy hull frame")},
		Text: "Robots weave trusses kilometers long, the spine of very large ships."},
	{ID: TechAsteroidHollowing, Name: "asteroid hollowing", Field: Engineering, SubArea: "habitats",
		Requires: []TechID{TechAsteroidCapture}, Effects: []Effect{action("hollow asteroid habitats")},
		Text: "Mined-out asteroids become shielded habitats, spun for gravity."},
	{ID: TechPlasmaOreSeparation, Name: "plasma ore separation", Field: Engineering, SubArea: "mining",
		Effects: []Effect{modify(ModIndustry, 0.1)},
		Text:    "Ore vaporized in a plasma torch separates into pure elements by mass. Industry output +10%."},
	{ID: TechSelfHealingAlloys, Name: "self-healing alloys", Field: Engineering, SubArea: "materials",
		Effects: []Effect{component("self-healing hull")},
		Text:    "Metals with embedded capsules that seal cracks as they form."},
	{ID: TechArcologies, Name: "arcologies", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{action("arcology construction")},
		Text:    "Whole cities in one sealed structure, housing, farms and factories together."},
	{ID: TechSkyhooks, Name: "rotating skyhooks", Field: Engineering, SubArea: "spacecraft",
		Requires: []TechID{TechCarbonNanotubes}, Effects: []Effect{action("skyhook launches")},
		Text: "Spinning tethers in low orbit catch cargo from suborbital hops and fling it onward."},
	{ID: TechOrbitalRings, Name: "orbital rings", Field: Engineering, SubArea: "construction",
		Requires: []TechID{TechSpaceElevator}, Effects: []Effect{modify(ModConstruction, 0.2)},
		Text: "A ring around a world, held up by its own spin, with tethers hanging to the ground. Construction capacity +20%."},
	{ID: TechSolarFurnaces, Name: "solar furnaces", Field: Engineering, SubArea: "mining",
		Effects: []Effect{modify(ModMining, 0.1)},
		Text:    "Huge mirrors focus sunlight to melt and refine ore in place. Mining output +10%."},
	{ID: TechONeillCylinders, Name: "O'Neill cylinders", Field: Engineering, SubArea: "habitats",
		Requires: []TechID{TechSpinHabitats}, Effects: []Effect{action("O'Neill cylinder construction")},
		Text: "Rotating cylinders kilometers long, with land, lakes and sky on the inside."},
	{ID: TechDiamondoid, Name: "diamondoid structures", Field: Engineering, SubArea: "materials",
		Requires: []TechID{TechGrapheneLaminates}, Effects: []Effect{modify(ModIndustry, 0.15)},
		Text: "Parts built atom by atom from diamond-like carbon. Industry output +15%."},

	{ID: TechDigitalTwins, Name: "digital twins", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModConstruction, 0.1)},
		Text:    "Every structure is simulated before it is built and while it runs. Construction capacity +10%."},
	{ID: TechDelayTolerantNetworking, Name: "delay-tolerant networking", Field: Computing, SubArea: "networks",
		Requires: []TechID{TechPlanetaryNetworks}, Effects: []Effect{modify(ModResearch, 0.05)},
		Text: "Networks that store and forward data across light-hours of delay. Research +5%."},
	{ID: TechNeuromorphic, Name: "neuromorphic processors", Field: Computing, SubArea: "AI",
		Effects: []Effect{modify(ModResearch, 0.1)},
		Text:    "Chips wired like neurons run learning models at a fraction of the power. Research +10%."},
	{ID: TechSwarmRobotics, Name: "swarm robotics", Field: Computing, SubArea: "automation",
		Requires: []TechID{TechIndustrialRobotics}, Effects: []Effect{modify(ModMining, 0.1)},
		Text: "Thousands of small cheap robots share work no single machine could do. Mining output +10%."},
	{ID: TechHomomorphicEncryption, Name: "homomorphic encryption", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("private data commons")},
		Text:    "Data can be computed on while it stays encrypted. Citizens can share data without exposing it."},
	{ID: TechQuantumComputing, Name: "fault-tolerant quantum computing", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{modify(ModResearch, 0.1)},
		Text:    "Error-corrected qubits simulate molecules and materials exactly. Research +10%."},
	{ID: TechRobotScientists, Name: "robot scientists", Field: Computing, SubArea: "AI",
		Requires: []TechID{TechMachineLearning}, Effects: []Effect{modify(ModResearch, 0.1)},
		Text: "Automated labs form hypotheses, run experiments and read the results day and night. Research +10%."},
	{ID: TechZeroKnowledge, Name: "zero-knowledge auditing", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("transparent ledgers")},
		Text:    "Proofs that accounts add up without showing the accounts. Public books can be checked by anyone."},
	{ID: TechMolecularAssemblers, Name: "molecular assemblers", Field: Computing, SubArea: "automation",
		Requires: []TechID{TechIndustrialRobotics}, Effects: []Effect{modify(ModIndustry, 0.2)},
		Text: "Machines that place molecules one at a time build almost anything from feedstock. Industry output +20%."},
	{ID: TechQuantumInternet, Name: "quantum internet", Field: Computing, SubArea: "networks",
		Requires: []TechID{TechQuantumCryptography}, Effects: []Effect{modify(ModResearch, 0.05)},
		Text: "Quantum computers linked by entanglement work as one. Research +5%."},
	{ID: TechSwarmIntelligence, Name: "swarm intelligence", Field: Computing, SubArea: "networks",
		Requires: []TechID{TechSwarmRobotics}, Effects: []Effect{action("coordinated drone swarms")},
		Text: "Simple machines that follow simple rules act together with purpose."},
	{ID: TechBrainEmulation, Name: "whole-brain emulation", Field: Computing, SubArea: "AI",
		Effects: []Effect{policy("uploaded minds")},
		Text:    "A scanned brain runs as software. Whether the copy is a person becomes a political question."},
	{ID: TechAlgorithmicAdministration, Name: "algorithmic administration", Field: Computing, SubArea: "AI",
		Effects: []Effect{policy("AI ministers")},
		Text:    "Software drafts budgets and rules faster than any ministry. Who answers for its mistakes is unclear."},
	{ID: TechCryptanalysis, Name: "post-quantum cryptanalysis", Field: Computing, SubArea: "cryptography",
		Requires: []TechID{TechQuantumComputing}, Effects: []Effect{action("codebreaking")},
		Text: "Old ciphers fall to quantum attacks, and some new ones too."},
	{ID: TechReversibleComputing, Name: "reversible computing", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModPower, 0.1)},
		Text:    "Logic that erases nothing wastes almost no heat, and data centers need far less power. Power output +10%."},

	{ID: TechPrecisionFermentation, Name: "precision fermentation", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModFarming, 0.1)},
		Text:    "Engineered yeasts brew proteins and fats in vats. Farm output +10%."},
	{ID: TechGeneDrives, Name: "gene drives", Field: Biology, SubArea: "genetics",
		Requires: []TechID{TechGeneTherapy}, Effects: []Effect{action("gene drives")},
		Text: "Genes that spread through a whole wild population in a few generations."},
	{ID: TechCulturedMeat, Name: "cultured meat", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModFarming, 0.1)},
		Text:    "Animal cells grown in bioreactors instead of animals. Farm output +10%."},
	{ID: TechRadioprotectiveGenes, Name: "radioprotective genes", Field: Biology, SubArea: "genetics",
		Requires: []TechID{TechGeneTherapy}, Effects: []Effect{policy("radiation-hardened colonists")},
		Text: "Genes borrowed from tardigrades help cells repair radiation damage."},
	{ID: TechPrintedOrgans, Name: "printed organs", Field: Biology, SubArea: "medicine",
		Effects: []Effect{policy("organ printing")},
		Text:    "Replacement organs printed from a patient's own cells."},
	{ID: TechXenoproteins, Name: "xenoprotein chemistry", Field: Biology, SubArea: "xenobiology",
		Requires: []TechID{TechXenobiology}, Effects: []Effect{modify(ModFarming, 0.1)},
		Text: "Alien biomass broken down and rebuilt into food we can eat. Farm output +10%."},
	{ID: TechPioneerMicrobes, Name: "pioneer microbes", Field: Biology, SubArea: "terraforming",
		Effects: []Effect{action("seed pioneer microbes")},
		Text:    "Hardy engineered microbes start soil and release oxygen on barren worlds."},
	{ID: TechNeuralRegeneration, Name: "neural regeneration", Field: Biology, SubArea: "medicine",
		Effects: []Effect{policy("neural repair")},
		Text:    "Damaged brains and spines regrow. Strokes and injuries are no longer for life."},
	{ID: TechXenopharmacology, Name: "xenopharmacology", Field: Biology, SubArea: "xenobiology",
		Requires: []TechID{TechXenobiology}, Effects: []Effect{policy("xenopharmaceuticals")},
		Text: "Drugs found in alien chemistry. Some cure, some do things no one expected."},
	{ID: TechSoilEcosystems, Name: "engineered soil ecosystems", Field: Biology, SubArea: "terraforming",
		Effects: []Effect{modify(ModFarming, 0.1)},
		Text:    "Designed communities of fungi, microbes and worms build fertile soil fast. Farm output +10%."},
	{ID: TechPantropy, Name: "pantropy", Field: Biology, SubArea: "genetics",
		Requires: []TechID{TechGravityAdaptation}, Effects: []Effect{modify(ModGravityStrain, -0.25)},
		Text: "People adapted by design to the worlds they live on. Gravity strain -25%."},
	{ID: TechBiosphereDesign, Name: "biosphere design", Field: Biology, SubArea: "terraforming",
		Requires: []TechID{TechPioneerMicrobes}, Effects: []Effect{action("designed ecosystems")},
		Text: "Whole ecosystems planned species by species for a world's climate."},
	{ID: TechAlienSymbiosis, Name: "alien symbiosis", Field: Biology, SubArea: "xenobiology",
		Requires: []TechID{TechXenobiology}, Effects: []Effect{action("alien symbionts")},
		Text: "Alien organisms that can live with us, and in us, to mutual benefit."},
	{ID: TechNegligibleSenescence, Name: "negligible senescence", Field: Biology, SubArea: "medicine",
		Requires: []TechID{TechLongevity}, Effects: []Effect{policy("ageless citizens")},
		Text: "Aging stops. Careers, families and inheritance change beyond recognition."},

	{ID: TechDigitalGovernment, Name: "digital government", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("digital government")},
		Text:    "Every permit, vote and record online, for every colony at once."},
	{ID: TechCitizensAssemblies, Name: "citizens' assemblies", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("citizens' assemblies")},
		Text:    "Randomly chosen citizens deliberate and decide hard questions."},
	{ID: TechBasicIncome, Name: "universal basic income", Field: Society, SubArea: "economics",
		Effects: []Effect{policy("basic income")},
		Text:    "Everyone gets enough to live on, working or not."},
	{ID: TechRestorativeJustice, Name: "restorative justice", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("restorative justice")},
		Text:    "Offenders repair the harm they did instead of only serving time."},
	{ID: TechPredictionMarkets, Name: "prediction markets", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndustry, 0.05)},
		Text:    "Bets on outcomes forecast better than experts, and planners listen. Industry output +5%."},
	{ID: TechInterstellarLaw, Name: "interstellar law", Field: Society, SubArea: "administration",
		Requires: []TechID{TechFederalCharter}, Effects: []Effect{policy("interstellar code")},
		Text: "One legal code for worlds years apart by light and days apart by warp."},
	{ID: TechFrontierMythology, Name: "frontier mythology", Field: Society, SubArea: "culture",
		Effects: []Effect{policy("frontier myth")},
		Text:    "Stories of the first settlers bind colonies to a common past."},
	{ID: TechSocialCredit, Name: "social credit", Field: Society, SubArea: "policing",
		Requires: []TechID{TechSurveillanceState}, Effects: []Effect{policy("social credit")},
		Text: "Every citizen scored, every score with consequences."},
	{ID: TechNarrativeWarfare, Name: "narrative warfare", Field: Society, SubArea: "propaganda",
		Requires: []TechID{TechMemeticEngineering}, Effects: []Effect{policy("narrative warfare")},
		Text: "Stories aimed at an enemy's people, to turn them against their leaders."},
	{ID: TechCharteredCompanies, Name: "chartered companies", Field: Society, SubArea: "economics",
		Effects: []Effect{policy("chartered companies")},
		Text:    "Private companies licensed to settle and run whole worlds."},
	{ID: TechLiquidDemocracy, Name: "liquid democracy", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("liquid democracy")},
		Text:    "Citizens vote directly or hand their vote to someone they trust, issue by issue."},
	{ID: TechXenosociology, Name: "xenosociology", Field: Society, SubArea: "culture",
		Effects: []Effect{action("contact protocols")},
		Text:    "Theory and drills for meeting minds that do not think like ours."},
	{ID: TechNeuralPrivacy, Name: "neural privacy law", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("cognitive liberty")},
		Text:    "Laws on who may read or change a mind, now that implants and scans can."},
	{ID: TechPostScarcity, Name: "post-scarcity economics", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndustry, 0.1)},
		Text:    "Economics for when machines make most things nearly free. Industry output +10%."},
	{ID: TechCenturyPlanning, Name: "century planning", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("century plans")},
		Text:    "Plans that outlive the planners, for projects that take generations."},

	{ID: TechPointDefense, Name: "close-in laser defense", Field: Military, SubArea: "defenses",
		Requires: []TechID{TechLasers}, Effects: []Effect{component("point defense laser")},
		Text: "Fast-tracking lasers burn down missiles and slugs before they hit."},
	{ID: TechMinefields, Name: "orbital minefields", Field: Military, SubArea: "defenses",
		Effects: []Effect{action("lay minefields")},
		Text:    "Clouds of smart mines deny an orbit to anyone without the codes."},
	{ID: TechRailguns, Name: "railguns", Field: Military, SubArea: "weapons",
		Requires: []TechID{TechCoilguns}, Effects: []Effect{component("railgun")},
		Text: "Rails carry huge currents to fire slugs faster than any coilgun."},
	{ID: TechReactiveArmor, Name: "reactive armor", Field: Military, SubArea: "armor",
		Requires: []TechID{TechCompositeArmor}, Effects: []Effect{component("reactive armor")},
		Text: "Plates that blast outward to break up incoming slugs and jets."},
	{ID: TechDropletRadiators, Name: "droplet radiators", Field: Military, SubArea: "armor",
		Effects: []Effect{component("heat-sink armor")},
		Text:    "Sprays of molten droplets shed heat fast, so armor can soak up laser hits."},
	{ID: TechDistributedCommand, Name: "distributed command", Field: Military, SubArea: "doctrine",
		Effects: []Effect{policy("distributed command")},
		Text:    "Captains act on intent rather than orders, which light lag makes stale."},
	{ID: TechKineticBombardment, Name: "kinetic bombardment", Field: Military, SubArea: "weapons",
		Effects: []Effect{action("orbital bombardment")},
		Text:    "Tungsten rods dropped from orbit hit like small nuclear weapons."},
	{ID: TechGroundLasers, Name: "ground-based laser batteries", Field: Military, SubArea: "defenses",
		Requires: []TechID{TechLasers}, Effects: []Effect{action("planetary laser batteries")},
		Text: "Laser arrays on the ground, powered by the grid, cover the orbits above."},
	{ID: TechParticleBeams, Name: "particle beams", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("particle beam")},
		Text:    "Neutral particle beams that pierce armor and wreck electronics inside."},
	{ID: TechBoronNitrideArmor, Name: "boron nitride armor", Field: Military, SubArea: "armor",
		Requires: []TechID{TechCompositeArmor}, Effects: []Effect{component("boron nitride armor")},
		Text: "Nanotube armor that is light, hard and stands up to heat."},
	{ID: TechDeterrence, Name: "deterrence doctrine", Field: Military, SubArea: "doctrine",
		Effects: []Effect{policy("deterrence")},
		Text:    "Weapons kept to make an attack too costly to start."},
	{ID: TechXRayLasers, Name: "bomb-pumped X-ray lasers", Field: Military, SubArea: "weapons",
		Requires: []TechID{TechShapedCharges}, Effects: []Effect{component("X-ray laser warhead")},
		Text: "A nuclear blast drives a burst of X-ray lasers at many targets at once."},
	{ID: TechOrbitalFortresses, Name: "orbital fortresses", Field: Military, SubArea: "defenses",
		Effects: []Effect{action("orbital fortresses")},
		Text:    "Armored stations that hold an orbit against fleets."},
	{ID: TechPlasmaMagnetospheres, Name: "plasma magnetospheres", Field: Military, SubArea: "armor",
		Effects: []Effect{component("magnetic shield")},
		Text:    "A bubble of magnetized plasma around a ship deflects charged particles and slows debris."},
	{ID: TechRelativisticWeapons, Name: "relativistic kinetic weapons", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("relativistic kill vehicle")},
		Text:    "Projectiles at a fair share of light speed strike with the energy of nuclear weapons."},
	{ID: TechTotalMobilization, Name: "total mobilization", Field: Military, SubArea: "doctrine",
		Effects: []Effect{policy("total mobilization")},
		Text:    "The whole economy turned to war on short notice."},
}
