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
	Modify                            // Modifier is multiplied by 1 + Value (a share: 0.1 is +10%)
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
	ModSolar                         // solar plant output, on top of ModPower
	ModSurvey                        // survey points of ships
	ModDetection                     // detection range: steps of sensorGain, not a share
	ModDrive                         // thrust and exhaust velocity of sublight drives
	ModRelayNeed                     // relays a colony needs for its people
	ModRelayRange                    // reach of compact and ship relays
	ModExhaust                       // exhaust velocity of sublight drives, on top of ModDrive
	ModShipbuilding                  // shipyard speed, on top of ModConstruction
	ModHullNeed                      // hull frames a ship needs for its mass
	ModLoading                       // loading and unloading speed of spaceports
	ModNuclear                       // nuclear plant output, on top of ModPower
	ModGoodsUse                      // consumer goods a person uses
	ModTerraforming                  // speed of terraformers
	ModWorkforce                     // share of the people who work
	ModOutdoors                      // people a world supports outside habitats
	ModStaff                         // staff facilities need
	ModPowerUse                      // power facilities use
	ModRelayLag                      // lag of colonies with too few relays

	NumModifiers
)

var modifierNames = [NumModifiers]string{"mining output", "farm output", "industry output",
	"power output", "construction capacity", "research", "gravity strain", "solar power output", "survey speed", "detection range",
	"sublight drives", "relays needed", "small relay range",
	"exhaust velocity", "ship construction speed", "hull frames needed", "spaceport loading speed", "nuclear power output",
	"consumer goods use", "terraforming speed", "working share", "people living outside habitats",
	"required staff", "power use", "relay lag"}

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
	ID      TechID
	Name    string
	Field   Field
	SubArea string // one of SubAreas[Field]
	Core    bool   // always unlocked; near the start of its field's line
	Effects []Effect
	Text    string // one or two sentences for the event log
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
	TechGravimetricSensors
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
	TechAutomatedPower // was scientific machine learning; saves that knew it know this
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
// first, except gravimetric sensors before the warp drive (decision, human). Each breakthrough in a field takes the first technology of its line
// that is neither known nor missed. See docs/design/technology.md.
var Lines = [NumFields][]TechID{
	Physics: {TechEntanglementRelay, TechFusionReactor, TechFusionDrive, TechGravimetricSensors, TechWarpDrive,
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
	Computing: {TechAutonomousProbes, TechPlanetaryNetworks, TechIndustrialRobotics,
		TechLogisticsOptimization, TechAutomatedPower, TechQuantumCryptography, TechPredictiveMaintenance, TechDigitalTwins,
		TechDelayTolerantNetworking, TechNeuromorphic, TechSwarmRobotics, TechHomomorphicEncryption, TechExocortex,
		TechQuantumComputing, TechRobotScientists, TechZeroKnowledge, TechMolecularAssemblers, TechQuantumInternet,
		TechStrongAI, TechSelfReplicators, TechSwarmIntelligence, TechBrainEmulation, TechAlgorithmicAdministration,
		TechCryptanalysis, TechReversibleComputing},
	Biology: {TechXenobiology, TechVerticalFarming, TechCryoSuspension, TechGeneTherapy, TechPrecisionFermentation,
		TechAtmosphericProcessors, TechSyntheticPhotosynthesis, TechTailoredCrops, TechGravityAdaptation,
		TechBiomining, TechGeneDrives, TechLongevity, TechArtificialWombs, TechCulturedMeat,
		TechRadioprotectiveGenes, TechPrintedOrgans, TechXenoproteins, TechPioneerMicrobes, TechNeuralRegeneration,
		TechXenopharmacology, TechSoilEcosystems, TechPantropy, TechBiosphereDesign, TechAlienSymbiosis,
		TechNegligibleSenescence},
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
		Effects: []Effect{modify(ModNuclear, 0.25), component("fusion reactor"), action("nuclear plants burn no fissiles")},
		Text:    "Magnetic confinement finally breaks even at commercial scale. Nuclear plants produce 25% more and run on fusion fuel instead of fissiles."},
	{ID: TechFusionDrive, Name: "fusion drive", Field: Physics, SubArea: "propulsion", Core: true,
		Effects: []Effect{component("fusion drive")},
		Text:    "A fusion plasma exhaust gives ships high thrust and high exhaust velocity."},
	{ID: TechGravimetricSensors, Name: "gravimetric sensors", Field: Physics, SubArea: "sensors",
		Effects: []Effect{modify(ModSurvey, 0.5)},
		Text:    "Instruments that weigh a world from orbit map its ores through solid rock. Survey speed +50%."},
	{ID: TechWarpDrive, Name: "warp drive", Field: Physics, SubArea: "FTL", Core: true,
		Effects: []Effect{component("warp drive"), component("warp fuel tank")},
		Text:    "The drive compresses spacetime ahead of a ship and expands it behind. Ships can leave the home system."},
	{ID: TechGasGiantHarvesting, Name: "gas giant harvesting", Field: Physics, SubArea: "energy", Core: true,
		Effects: []Effect{action("gas giant skimming"), component("helium-3 skimmer"), component("propellant refinery")},
		Text:    "Scoops in the upper atmospheres of gas and ice giants collect helium-3 for fusion fuel and volatiles that ships refine into propellant."},
	{ID: TechRelayBandwidth, Name: "multiplexed entanglement", Field: Physics, SubArea: "FTL",
		Effects: []Effect{modify(ModRelayNeed, -0.5)},
		Text:    "One relay pair carries many channels at once. Colonies need 50% fewer relays for their population."},
	{ID: TechCompactRelays, Name: "compact relays", Field: Physics, SubArea: "FTL",
		Effects: []Effect{modify(ModRelayRange, 0.5)},
		Text:    "Better pairs in the same small casing. Compact relays and ship relays reach 50% farther."},
	{ID: TechSurveyTelescopes, Name: "interferometric telescopes", Field: Physics, SubArea: "sensors",
		Effects: []Effect{modify(ModDetection, 1), component("survey telescope")},
		Text:    "Linked telescopes resolve planets around nearby stars. Detection range +1."},
	{ID: TechSuperconductors, Name: "room-temperature superconductors", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModPower, 0.15), modify(ModIndustry, 0.25)},
		Text:    "Lossless power lines and cheap strong magnets. Power output +15%, industry +25%."},
	{ID: TechAntimatterCatalysis, Name: "antimatter catalysis", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModNuclear, 0.3)},
		Text:    "Traces of antimatter ignite fusion in small reactors. Nuclear power output +30%. Containment failures are catastrophic."},

	{ID: TechOrbitalAssembly, Name: "orbital assembly", Field: Engineering, SubArea: "spacecraft", Core: true,
		Effects: []Effect{facility(Shipyard), component("ship construction module")},
		Text:    "Robotic yards in orbit build large spacecraft. Shipyards can be built, and ships can carry a small construction yard."},
	{ID: TechLifeSupport, Name: "closed-loop life support", Field: Engineering, SubArea: "habitats", Core: true,
		Effects: []Effect{facility(HabitatModule)},
		Text:    "Air, water and food recycled for years without resupply. Habitat modules can be built, but life in them without proper gravity wears people down."},
	{ID: TechAutomatedMining, Name: "automated mining", Field: Engineering, SubArea: "mining", Core: true,
		Effects: []Effect{modify(ModMining, 0.2), facility(AutomatedMine)},
		Text:    "Autonomous haulers and drills run around the clock. Mining output +20%, and mines that need no staff can be built."},
	{ID: TechModularConstruction, Name: "modular construction", Field: Engineering, SubArea: "construction",
		Effects: []Effect{modify(ModConstruction, 0.25)},
		Text:    "Standard prefabricated modules speed up every project. Construction capacity +25%."},
	{ID: TechCarbonNanotubes, Name: "carbon nanotube production", Field: Engineering, SubArea: "materials",
		Effects: []Effect{modify(ModIndustry, 0.1)},
		Text:    "Bulk nanotube fibers make lighter, stronger parts. Industry output +10%."},
	{ID: TechSpaceElevator, Name: "space elevator", Field: Engineering, SubArea: "construction",
		Effects: []Effect{modify(ModConstruction, 0.15)},
		Text:    "A tether to geostationary orbit makes lifting cargo cheap. Construction capacity +15%."},
	{ID: TechAsteroidCapture, Name: "asteroid capture", Field: Engineering, SubArea: "mining", Core: true,
		Effects: []Effect{action("asteroid capture")},
		Text:    "Ships with a tow rig can push asteroids and comets out of their belts. A captured rock throws out part of its own mass to move, and what is left can be mined where it arrives."},
	{ID: TechMetallicHydrogen, Name: "metastable metallic hydrogen", Field: Engineering, SubArea: "materials",
		Effects: []Effect{modify(ModExhaust, 0.25)},
		Text:    "Hydrogen squeezed into a metal that stays solid at low pressure makes a fierce propellant. Exhaust velocity of sublight drives +25%."},
	{ID: TechSpinHabitats, Name: "rotating habitats", Field: Engineering, SubArea: "habitats", Core: true,
		Effects: []Effect{action("spin gravity in habitats")},
		Text:    "Habitats spin to give the people in them full gravity. Habitat colonies no longer suffer gravity strain."},
	{ID: TechDeepDrilling, Name: "deep crust drilling", Field: Engineering, SubArea: "mining",
		Effects: []Effect{modify(ModMining, 0.15)},
		Text:    "Boreholes reach ores tens of kilometers down. Mining output +15%."},

	{ID: TechIndustrialRobotics, Name: "industrial robotics", Field: Computing, SubArea: "automation", Core: true,
		Effects: []Effect{facility(AutomatedFactory), modify(ModStaff, -0.1)},
		Text:    "General-purpose robots work every factory line. Automated factories need no staff, but 5 times the power; every facility needs 10% less staff."},
	{ID: TechPlanetaryNetworks, Name: "planetary data networks", Field: Computing, SubArea: "networks",
		Effects: []Effect{modify(ModResearch, 0.1)},
		Text:    "Every lab shares data with every other in real time. Research +10%."},
	{ID: TechAutomatedPower, Name: "automated power generation", Field: Computing, SubArea: "automation", Core: true,
		Effects: []Effect{facility(AutomatedNuclearPlant), facility(AutomatedSolarPlant), facility(AutomatedRenewablePlant), modify(ModPower, 0.1)},
		Text:    "Power plants that run themselves. Automated plants of every kind need no staff, but make half the power; power output +10%."},
	{ID: TechAutonomousProbes, Name: "autonomous probes", Field: Computing, SubArea: "automation", Core: true,
		Effects: []Effect{component("autonomous probe core")},
		Text:    "Probes that plan their own work without waiting for orders. A ship with an autonomous probe core needs no crew."},
	{ID: TechQuantumCryptography, Name: "quantum cryptography", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("secure communications")},
		Text:    "Eavesdropping on quantum links is detectable. The secure communications policy halves the chance of a coup, but scientists dislike the secrecy."},
	{ID: TechLogisticsOptimization, Name: "logistics optimization", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModLoading, 0.5)},
		Text:    "Every crane, truck and launch slot runs on one plan. Spaceports load and unload 50% faster."},
	{ID: TechStrongAI, Name: "strong AI", Field: Computing, SubArea: "AI",
		Effects: []Effect{modify(ModResearch, 0.5), modify(ModStaff, -0.2), policy("safety regulation")},
		Text:    "Minds that think as well as people, and faster. Research +50%, and every facility needs 20% less staff. Their goals may not stay ours: research labs risk accidents."},
	{ID: TechSelfReplicators, Name: "self-replicating machines", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModIndustry, 1), component("von Neumann module"), policy("safety regulation")},
		Text:    "Factories that build copies of themselves. Industry output +100%, and ships with a von Neumann module copy themselves from the rocks of a belt. Runaway replication is a real risk: factories risk accidents."},
	{ID: TechExocortex, Name: "exocortex implants", Field: Computing, SubArea: "networks",
		Effects: []Effect{modify(ModResearch, 0.25)},
		Text:    "Neural implants link researchers to shared memory. Research +25%."},
	{ID: TechPredictiveMaintenance, Name: "predictive maintenance", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModStaff, -0.2)},
		Text:    "Machines report wear before they fail. Every facility needs 20% less staff."},

	{ID: TechVerticalFarming, Name: "vertical farming", Field: Biology, SubArea: "agriculture", Core: true,
		Effects: []Effect{facility(SelfContainedFarm), modify(ModFarming, 0.2)},
		Text:    "Stacked, lit, climate-controlled farms. Self-contained farms can be built on bodies with habitability 0. Farm output +20%."},
	{ID: TechGeneTherapy, Name: "gene therapy", Field: Biology, SubArea: "medicine",
		Effects: []Effect{action("fewer deaths")},
		Text:    "Inherited diseases can be cured. Deaths -15%."},
	{ID: TechSyntheticPhotosynthesis, Name: "synthetic photosynthesis", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModFarming, 0.25)},
		Text:    "Engineered catalysts turn light, water and carbon dioxide into sugar. Farm output +25%."},
	{ID: TechXenobiology, Name: "xenobiology", Field: Biology, SubArea: "xenobiology", Core: true,
		Effects: []Effect{action("study alien biospheres")},
		Text:    "Methods for studying life that does not share our chemistry. Surveys from orbit can find signs of life, and colonies can study it."},
	{ID: TechCryoSuspension, Name: "cryogenic suspension", Field: Biology, SubArea: "medicine", Core: true,
		Effects: []Effect{component("cryo berths"), component("cryo colony module")},
		Text:    "People can sleep through long voyages. Cryo berths carry five times the passengers of a cabin, and people in cryo ship modules use no supplies."},
	{ID: TechArtificialWombs, Name: "artificial wombs", Field: Biology, SubArea: "genetics",
		Effects: []Effect{policy("artificial wombs")},
		Text:    "Children can be grown outside the body. A policy becomes available that keeps births from falling below half, against the wishes of the clergy."},
	{ID: TechTailoredCrops, Name: "tailored crops", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModFarming, 0.15)},
		Text:    "Crops designed for each colony's light and soil. Farm output +15%."},
	{ID: TechAtmosphericProcessors, Name: "atmospheric processors", Field: Biology, SubArea: "terraforming", Core: true,
		Effects: []Effect{action("terraforming"), facility(Terraformer)},
		Text:    "Microbial and chemical plants slowly change a world's air. Terraformers become available."},
	{ID: TechLongevity, Name: "longevity treatments", Field: Biology, SubArea: "medicine",
		Effects: []Effect{policy("longevity treatments")},
		Text:    "Aging slows. A policy becomes available: fewer deaths, but fewer births too."},
	{ID: TechBiomining, Name: "biomining", Field: Biology, SubArea: "genetics",
		Effects: []Effect{modify(ModMining, 0.15)},
		Text:    "Engineered microbes leach metals from low-grade ore. Mining output +15%."},

	{ID: TechPlanetaryAdministration, Name: "planetary administration", Field: Society, SubArea: "administration", Core: true,
		Effects: []Effect{facility(AdminCenter)},
		Text:    "Rules for governing settlements beyond the home world. A colony with an administrative center has no stability penalty for its distance from the capital."},
	{ID: TechMediaAnalytics, Name: "mass media analytics", Field: Society, SubArea: "propaganda",
		Effects: []Effect{action("targeted propaganda")},
		Text:    "Public opinion can be measured, and shaped, in real time. Propaganda works 50% better."},
	{ID: TechPredictivePolicing, Name: "predictive policing", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("predictive policing")},
		Text:    "Unrest can be forecast before it starts. Under a new policy defense installations police twice as well, but labor resents it."},
	{ID: TechPlannedEconomy, Name: "computational planning", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndustry, 0.1), policy("five-year plans")},
		Text:    "Central plans that actually add up. Industry output +10%. Five-year plans can put construction before consumer goods."},
	{ID: TechUniversalEducation, Name: "universal higher education", Field: Society, SubArea: "culture",
		Effects: []Effect{action("university research")},
		Text:    "Free university for everyone. Schools give 3 research points a day instead of 1."},
	{ID: TechBehavioralEconomics, Name: "behavioral economics", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModGoodsUse, -0.15)},
		Text:    "Policies that work with human habits instead of against them. People use 15% fewer consumer goods."},
	{ID: TechMemeticEngineering, Name: "memetic engineering", Field: Society, SubArea: "propaganda",
		Effects: []Effect{action("propaganda without favoritism")},
		Text:    "Ideas designed to spread. Pleasing one faction with propaganda no longer costs the others' loyalty."},
	{ID: TechFederalCharter, Name: "federal charter", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("federation")},
		Text:    "Colonies can share power with the capital instead of obeying it. A federation makes them more stable; the military dislikes it."},
	{ID: TechSurveillanceState, Name: "total surveillance", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("total surveillance")},
		Text:    "Every camera, every message, every purchase, in one database. A new policy doubles the limit of policing and halves the chance of a coup."},
	{ID: TechCulturalPreservation, Name: "cultural preservation", Field: Society, SubArea: "culture",
		Effects: []Effect{policy("heritage programs")},
		Text:    "Colonies keep the home world's culture alive, or build their own. Heritage programs halve the growth of decadence."},

	{ID: TechKineticInterceptors, Name: "kinetic interceptors", Field: Military, SubArea: "defenses", Core: true,
		Effects: []Effect{facility(Defense), component("kinetic interceptor")},
		Text:    "Missiles that destroy targets by impact. Defense installations can be built, and ships can carry interceptors with firepower 10."},
	{ID: TechMilitaryDoctrine, Name: "space warfare doctrine", Field: Military, SubArea: "doctrine", Core: true,
		Effects: []Effect{policy("standing navy"), component("troop bay")},
		Text:    "How to fight where light lag and orbits rule. Ships can carry troops, and a standing navy policy makes warships stronger at the expense of industry."},
	{ID: TechCompositeArmor, Name: "composite armor", Field: Military, SubArea: "armor",
		Effects: []Effect{component("composite armor")},
		Text:    "Layered ceramics and fibers stop fragments and lasers. 100 hit points each."},
	{ID: TechCoilguns, Name: "coilguns", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("coilgun")},
		Text:    "Magnetic coils throw slugs at kilometers per second. Firepower 25."},
	{ID: TechLasers, Name: "high-energy lasers", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("laser battery")},
		Text:    "Megawatt lasers burn targets at light speed. Laser batteries have firepower 30."},
	{ID: TechWhippleShielding, Name: "Whipple shielding", Field: Military, SubArea: "armor",
		Effects: []Effect{component("Whipple shield")},
		Text:    "Thin spaced layers vaporize debris before it reaches the hull. 40 hit points each, at little mass."},
	{ID: TechShapedCharges, Name: "nuclear shaped charges", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("nuclear shaped charge")},
		Text:    "Nuclear explosions focused into narrow jets of plasma. Firepower 40."},
	{ID: TechElectronicWarfare, Name: "electronic warfare", Field: Military, SubArea: "doctrine",
		Effects: []Effect{component("ECM suite")},
		Text:    "Jamming and spoofing of sensors and links. Each ECM suite in orbit cuts the damage enemy fleets still deal there by 10%, down to half."},
	{ID: TechMarineCorps, Name: "boarding doctrine", Field: Military, SubArea: "doctrine",
		Effects: []Effect{action("trained landing troops")},
		Text:    "Troops trained to seize stations and ships. Landing troops fight 50% harder."},

	{ID: TechGravityAdaptation, Name: "gravity adaptation", Field: Biology, SubArea: "medicine",
		Effects: []Effect{modify(ModGravityStrain, -0.5)},
		Text:    "Loading exercise, bone drugs and gene therapy keep bodies sound in low and high gravity. Gravity strain -50%."},

	{ID: TechPerovskiteSolar, Name: "perovskite solar cells", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModSolar, 0.1)},
		Text:    "Cheap printed cells stacked on silicon catch more of the spectrum. Solar plant output +10%."},
	{ID: TechLaserSails, Name: "laser sails", Field: Physics, SubArea: "propulsion",
		Effects: []Effect{facility(SailLaser), component("laser sail")},
		Text:    "Banks of lasers push ships that carry a light sail. A ship with a sail saves propellant leaving or reaching a body with a laser sail station."},
	{ID: TechNeutrinoDetectors, Name: "neutrino detectors", Field: Physics, SubArea: "sensors",
		Effects: []Effect{modify(ModDetection, 1), modify(ModSurvey, 0.5)},
		Text:    "Detectors that catch the neutrinos of distant reactors and stars, through anything in the way. Detection range +1, survey speed +50%."},
	{ID: TechTunedWarpCoils, Name: "tuned warp coils", Field: Physics, SubArea: "FTL",
		Effects: []Effect{component("tuned warp drive")},
		Text:    "Coils tuned to the drive's resonance compress spacetime harder. Tuned warp drives fly 0.15 light-years a day."},
	{ID: TechGravitationalWaves, Name: "gravitational wave astronomy", Field: Physics, SubArea: "sensors",
		Effects: []Effect{modify(ModDetection, 1), modify(ModSurvey, 0.5)},
		Text:    "Space interferometers hear merging stars and compact objects across the galaxy. Detection range +1, survey speed +50%."},
	{ID: TechPulsedFusion, Name: "pulsed fusion propulsion", Field: Physics, SubArea: "propulsion",
		Effects: []Effect{component("pulsed fusion drive")},
		Text:    "Fuel pellets imploded by lasers, one after another, push a ship harder than steady plasma, with twice the exhaust velocity."},
	{ID: TechLongCoherence, Name: "long-coherence entanglement", Field: Physics, SubArea: "FTL",
		Effects: []Effect{action("unlimited small relays"), facility(CompactRelay)},
		Text:    "Entangled pairs that stay linked for years need no bulky upkeep. Compact and ship relays reach any distance, and relay stations are rebuilt as compact relays."},
	{ID: TechAneutronicFusion, Name: "aneutronic fusion", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModNuclear, 0.25)},
		Text:    "Proton-boron fusion makes almost no neutrons and turns straight into electricity. Nuclear power output +25%."},
	{ID: TechShapedFieldWarp, Name: "shaped-field warp drive", Field: Physics, SubArea: "FTL",
		Effects: []Effect{component("shaped-field warp drive")},
		Text:    "A thinner, better-shaped warp bubble costs less energy for the same distortion. Shaped-field warp drives fly 0.25 light-years a day."},
	{ID: TechSolarGravitationalLens, Name: "solar gravitational lens", Field: Physics, SubArea: "sensors",
		Effects: []Effect{modify(ModDetection, 1), modify(ModSurvey, 0.5)},
		Text:    "A telescope 550 AU out uses the Sun's gravity as a lens and maps planets of other stars. Detection range +1, survey speed +50%."},
	{ID: TechMagneticNozzles, Name: "magnetic nozzles", Field: Physics, SubArea: "propulsion",
		Effects: []Effect{modify(ModDrive, 0.5)},
		Text:    "Magnetic fields instead of walls shape the exhaust. Thrust and exhaust velocity of every sublight drive +50%."},
	{ID: TechLatticeWarp, Name: "lattice warp fields", Field: Physics, SubArea: "FTL",
		Effects: []Effect{component("lattice warp drive")},
		Text:    "Many small warp cells in a lattice act as one large bubble. Lattice warp drives fly 0.4 light-years a day."},
	{ID: TechAntimatterDrive, Name: "antimatter drive", Field: Physics, SubArea: "propulsion",
		Effects: []Effect{component("antimatter drive")},
		Text:    "Annihilation heats propellant to extreme speeds. One containment failure destroys the ship."},
	{ID: TechCasimirStorage, Name: "Casimir cavity storage", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModPower, 0.5)},
		Text:    "Nanoscale cavities store energy in vacuum forces, smoothing every grid. Power output +50%."},

	{ID: TechRegolithSintering, Name: "regolith sintering", Field: Engineering, SubArea: "construction",
		Effects: []Effect{modify(ModConstruction, 0.1)},
		Text:    "Microwaves fuse local dust into bricks and slabs. Construction capacity +10%."},
	{ID: TechOrbitalPrinting, Name: "in-orbit additive manufacturing", Field: Engineering, SubArea: "spacecraft",
		Effects: []Effect{modify(ModShipbuilding, 0.5)},
		Text:    "Hull structures printed in orbit, too large and thin to survive a launch. Ship construction speed +50%."},
	{ID: TechInflatableHabitats, Name: "inflatable habitats", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{facility(InflatableHabitat)},
		Text:    "Layered fabric modules arrive folded and open into large living space. Inflatable habitats, much cheaper and lighter than habitat modules, can be built."},
	{ID: TechMassDrivers, Name: "lunar mass drivers", Field: Engineering, SubArea: "mining",
		Effects: []Effect{modify(ModMining, 0.2)},
		Text:    "Electromagnetic rails throw ore off airless worlds without rockets. Mining output +20%."},
	{ID: TechGrapheneLaminates, Name: "graphene laminates", Field: Engineering, SubArea: "materials",
		Effects: []Effect{modify(ModIndustry, 0.2)},
		Text:    "Sheets of carbon one atom thick, stacked into light, strong, conductive parts. Industry output +20%."},
	{ID: TechKilometerTrusses, Name: "kilometer-scale trusses", Field: Engineering, SubArea: "spacecraft",
		Effects: []Effect{modify(ModHullNeed, -0.25)},
		Text:    "Robots weave trusses kilometers long, the spine of very large ships. Ships need 25% fewer hull frames for their size."},
	{ID: TechAsteroidHollowing, Name: "asteroid hollowing", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{facility(HollowAsteroid)},
		Text:    "Asteroids and comets become shielded habitats, spun for gravity. Colonies in a belt can carve habitats out of its rocks without any other materials."},
	{ID: TechPlasmaOreSeparation, Name: "plasma ore separation", Field: Engineering, SubArea: "mining",
		Effects: []Effect{modify(ModIndustry, 0.25)},
		Text:    "Ore vaporized in a plasma torch separates into pure elements by mass. Industry output +25%."},
	{ID: TechSelfHealingAlloys, Name: "self-healing alloys", Field: Engineering, SubArea: "materials",
		Effects: []Effect{component("self-healing hull")},
		Text:    "Metals with embedded capsules that seal cracks as they form. Ships with a self-healing hull repair themselves anywhere."},
	{ID: TechArcologies, Name: "arcologies", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{facility(Arcology)},
		Text:    "Whole cities in one sealed structure, housing, farms and factories together. Arcologies, which house ten times as many people as a habitat module, can be built."},
	{ID: TechSkyhooks, Name: "rotating skyhooks", Field: Engineering, SubArea: "spacecraft",
		Effects: []Effect{modify(ModLoading, 1)},
		Text:    "Spinning tethers in low orbit catch cargo from suborbital hops and fling it onward. Spaceports load and unload ships twice as fast."},
	{ID: TechOrbitalRings, Name: "orbital rings", Field: Engineering, SubArea: "construction",
		Effects: []Effect{modify(ModConstruction, 0.4)},
		Text:    "A ring around a world, held up by its own spin, with tethers hanging to the ground. Construction capacity +40%."},
	{ID: TechSolarFurnaces, Name: "solar furnaces", Field: Engineering, SubArea: "mining",
		Effects: []Effect{modify(ModMining, 0.5)},
		Text:    "Huge mirrors focus sunlight to melt and refine ore in place. Mining output +50%."},
	{ID: TechONeillCylinders, Name: "O'Neill cylinders", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{facility(ONeillCylinder)},
		Text:    "Rotating cylinders kilometers long, with land, lakes and sky on the inside. O'Neill cylinders, which house 50 million people and feed and power them, can be built in enough sunlight."},
	{ID: TechDiamondoid, Name: "diamondoid structures", Field: Engineering, SubArea: "materials",
		Effects: []Effect{modify(ModIndustry, 0.5)},
		Text:    "Parts built atom by atom from diamond-like carbon. Industry output +50%."},

	{ID: TechDigitalTwins, Name: "digital twins", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModConstruction, 0.2)},
		Text:    "Every structure is simulated before it is built and while it runs. Construction capacity +20%."},
	{ID: TechDelayTolerantNetworking, Name: "delay-tolerant networking", Field: Computing, SubArea: "networks",
		Effects: []Effect{modify(ModRelayLag, -0.5)},
		Text:    "Networks that store data and forward it when a channel is free. Too few relays delay signals half as long."},
	{ID: TechNeuromorphic, Name: "neuromorphic processors", Field: Computing, SubArea: "AI",
		Effects: []Effect{modify(ModResearch, 0.2)},
		Text:    "Chips wired like neurons run learning models at a fraction of the power. Research +20%."},
	{ID: TechSwarmRobotics, Name: "swarm robotics", Field: Computing, SubArea: "automation",
		Effects: []Effect{facility(AutomatedYard), modify(ModStaff, -0.1)},
		Text:    "Thousands of small cheap robots share work no single machine could do. Automated construction yards need no staff, but 5 times the power; every facility needs 10% less staff."},
	{ID: TechHomomorphicEncryption, Name: "homomorphic encryption", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("private data commons")},
		Text:    "Data can be computed on while it stays encrypted. The private data commons policy opens it to research (+10%), at the cost of the industrialists who own it."},
	{ID: TechQuantumComputing, Name: "fault-tolerant quantum computing", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{modify(ModResearch, 0.2)},
		Text:    "Error-corrected qubits simulate molecules and materials exactly. Research +20%."},
	{ID: TechRobotScientists, Name: "robot scientists", Field: Computing, SubArea: "AI",
		Effects: []Effect{facility(AutomatedLab), modify(ModStaff, -0.1)},
		Text:    "Machines form hypotheses, run experiments and read the results day and night. Automated research labs need no staff, but 5 times the power; every facility needs 10% less staff."},
	{ID: TechZeroKnowledge, Name: "zero-knowledge auditing", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("transparent ledgers")},
		Text:    "Proofs that accounts add up without showing the accounts. Under the transparent ledgers policy a corrupt leader costs no stability or satisfaction; industrialists dislike the scrutiny."},
	{ID: TechMolecularAssemblers, Name: "molecular assemblers", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModIndustry, 0.25)},
		Text:    "Machines that place molecules one at a time build almost anything from feedstock. Industry output +25%."},
	{ID: TechQuantumInternet, Name: "quantum internet", Field: Computing, SubArea: "networks",
		Effects: []Effect{action("shared quantum research")},
		Text:    "Quantum computers linked by entanglement work as one. Research +2% for each colony in relay contact with the capital, up to +20%."},
	{ID: TechSwarmIntelligence, Name: "swarm intelligence", Field: Computing, SubArea: "networks",
		Effects: []Effect{component("drone swarm")},
		Text:    "Simple machines that follow simple rules act together with purpose. Drone swarms fight for a ship without any crew."},
	{ID: TechBrainEmulation, Name: "whole-brain emulation", Field: Computing, SubArea: "AI",
		Effects: []Effect{policy("uploaded minds")},
		Text:    "A scanned brain runs as software. The uploaded minds policy cuts deaths by 25% and adds 10% to the working share, but the clergy holds that a copy is no person."},
	{ID: TechAlgorithmicAdministration, Name: "algorithmic administration", Field: Computing, SubArea: "AI",
		Effects: []Effect{policy("AI ministers"), modify(ModStaff, -0.1)},
		Text:    "Software drafts budgets and rules faster than any ministry. Every facility needs 10% less staff. Under the AI ministers policy the leader's traits have no effect; scientists approve, labor does not."},
	{ID: TechCryptanalysis, Name: "post-quantum cryptanalysis", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{action("codebreaking")},
		Text:    "Old ciphers fall to quantum attacks, and alien ones too. Firepower +20% against alien fleets, and their targets and arrival dates are known when they set out."},
	{ID: TechReversibleComputing, Name: "reversible computing", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModPowerUse, -0.25)},
		Text:    "Logic that erases nothing wastes almost no heat. Facilities use 25% less power."},

	{ID: TechPrecisionFermentation, Name: "precision fermentation", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{facility(FermentationPlant)},
		Text:    "Engineered yeasts brew proteins and fats in vats. Fermentation plants make food from volatiles and power with a tenth of a farm's staff, whatever the sky does."},
	{ID: TechGeneDrives, Name: "gene drives", Field: Biology, SubArea: "genetics",
		Effects: []Effect{action("harmless use of biospheres")},
		Text:    "Genes that spread through a whole wild population in a few generations. Exploited biospheres yield twice the biomass, and exploiting them angers no one."},
	{ID: TechCulturedMeat, Name: "cultured meat", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModFarming, 0.2)},
		Text:    "Animal cells grown in bioreactors instead of animals. Farm output +20%."},
	{ID: TechRadioprotectiveGenes, Name: "radioprotective genes", Field: Biology, SubArea: "genetics",
		Effects: []Effect{action("radiation resistance")},
		Text:    "Genes borrowed from tardigrades help cells repair radiation damage. Worlds without a magnetic field or thick air lose no habitability to radiation."},
	{ID: TechPrintedOrgans, Name: "printed organs", Field: Biology, SubArea: "medicine",
		Effects: []Effect{action("fewer deaths")},
		Text:    "Replacement organs printed from a patient's own cells. Deaths -15%."},
	{ID: TechXenoproteins, Name: "xenoprotein chemistry", Field: Biology, SubArea: "xenobiology",
		Effects: []Effect{modify(ModFarming, 0.2)},
		Text:    "Alien biomass broken down and rebuilt into food we can eat. Farm output +20%."},
	{ID: TechPioneerMicrobes, Name: "pioneer microbes", Field: Biology, SubArea: "terraforming",
		Effects: []Effect{modify(ModTerraforming, 0.5)},
		Text:    "Hardy engineered microbes start soil and release oxygen on barren worlds. Terraforming speed +50%."},
	{ID: TechNeuralRegeneration, Name: "neural regeneration", Field: Biology, SubArea: "medicine",
		Effects: []Effect{modify(ModWorkforce, 0.1)},
		Text:    "Damaged brains and spines regrow. Strokes and injuries are no longer for life. Working share of the population +10%."},
	{ID: TechXenopharmacology, Name: "xenopharmacology", Field: Biology, SubArea: "xenobiology",
		Effects: []Effect{action("fewer deaths")},
		Text:    "Drugs found in alien chemistry. Deaths -5% for each studied biosphere, up to -25%."},
	{ID: TechSoilEcosystems, Name: "engineered soil ecosystems", Field: Biology, SubArea: "terraforming",
		Effects: []Effect{modify(ModFarming, 0.25), modify(ModOutdoors, 0.25)},
		Text:    "Designed communities of fungi, microbes and worms build fertile soil fast. Farm output +25%, and habitable worlds support 25% more people outside habitats."},
	{ID: TechPantropy, Name: "pantropy", Field: Biology, SubArea: "genetics",
		Effects: []Effect{modify(ModGravityStrain, -0.25), action("settlements on harsher worlds")},
		Text:    "People adapted by design to the worlds they live on. Gravity strain -25%, and people can live outside habitats from habitability 20 instead of 30."},
	{ID: TechBiosphereDesign, Name: "biosphere design", Field: Biology, SubArea: "terraforming",
		Effects: []Effect{modify(ModTerraforming, 1)},
		Text:    "Whole ecosystems planned species by species for a world's climate. Terraforming speed +100%."},
	{ID: TechAlienSymbiosis, Name: "alien symbiosis", Field: Biology, SubArea: "xenobiology",
		Effects: []Effect{policy("alien symbionts")},
		Text:    "Alien organisms that can live with us, and in us, to mutual benefit. A policy becomes available for colonies on living worlds: more births and more food, against the wishes of the clergy."},
	{ID: TechNegligibleSenescence, Name: "negligible senescence", Field: Biology, SubArea: "medicine",
		Effects: []Effect{policy("ageless citizens")},
		Text:    "Aging stops. Careers, families and inheritance change beyond recognition. A policy becomes available: far fewer deaths, half the births."},

	{ID: TechDigitalGovernment, Name: "digital government", Field: Society, SubArea: "administration",
		Effects: []Effect{action("fast administration")},
		Text:    "Every permit, vote and record online, for every colony at once. Fatigue from government actions wears off twice as fast."},
	{ID: TechCitizensAssemblies, Name: "citizens' assemblies", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("citizens' assemblies")},
		Text:    "Randomly chosen citizens deliberate and decide hard questions. A new policy pleases labor and colonists at the cost of industrialists and the military."},
	{ID: TechBasicIncome, Name: "universal basic income", Field: Society, SubArea: "economics",
		Effects: []Effect{policy("basic income")},
		Text:    "Everyone gets enough to live on, working or not. Under a new policy labor is content, but people buy more and work less."},
	{ID: TechRestorativeJustice, Name: "restorative justice", Field: Society, SubArea: "policing",
		Effects: []Effect{action("riots without damage")},
		Text:    "Offenders repair the harm they did instead of only serving time. Riots destroy no facilities, and stability recovers twice as fast."},
	{ID: TechPredictionMarkets, Name: "prediction markets", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndustry, 0.15)},
		Text:    "Bets on outcomes forecast better than experts, and planners listen. Industry output +15%."},
	{ID: TechInterstellarLaw, Name: "interstellar law", Field: Society, SubArea: "administration",
		Effects: []Effect{action("lawful wars")},
		Text:    "One legal code for worlds years apart by light and days apart by warp. Declaring war costs half the relation, and others accept peace sooner."},
	{ID: TechFrontierMythology, Name: "frontier mythology", Field: Society, SubArea: "culture",
		Effects: []Effect{policy("frontier myth")},
		Text:    "Stories of the first settlers bind colonies to a common past. Under a new policy small colonies have 50% more births."},
	{ID: TechSocialCredit, Name: "social credit", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("social credit")},
		Text:    "Every citizen scored, every score with consequences. A new policy makes every colony more stable and several factions unhappy."},
	{ID: TechNarrativeWarfare, Name: "narrative warfare", Field: Society, SubArea: "propaganda",
		Effects: []Effect{action("narrative diplomacy")},
		Text:    "Stories aimed at another state's people, to turn them in our favor. Relations with other states settle 15 points higher."},
	{ID: TechCharteredCompanies, Name: "chartered companies", Field: Society, SubArea: "economics",
		Effects: []Effect{policy("chartered companies")},
		Text:    "Private companies licensed to settle and run whole worlds. Under a new policy mining and industry outside the capital make 25% more, but colonists resent it."},
	{ID: TechLiquidDemocracy, Name: "liquid democracy", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("liquid democracy")},
		Text:    "Citizens vote directly or hand their vote to someone they trust, issue by issue. A new policy pleases a republic and doubles the speed of reforms; the military dislikes it."},
	{ID: TechXenosociology, Name: "xenosociology", Field: Society, SubArea: "culture",
		Effects: []Effect{action("contact protocols")},
		Text:    "Theory and drills for meeting minds that do not think like ours. New contacts start 20 points friendlier, and we know the traits of a species at first sight."},
	{ID: TechNeuralPrivacy, Name: "neural privacy law", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("cognitive liberty")},
		Text:    "Laws on who may read or change a mind, now that implants and scans can. Scientists and labor welcome them, but they rule out total surveillance and social credit."},
	{ID: TechPostScarcity, Name: "post-scarcity economics", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndustry, 0.5)},
		Text:    "Economics for when machines make most things nearly free. Industry output +50%."},
	{ID: TechCenturyPlanning, Name: "century planning", Field: Society, SubArea: "administration",
		Effects: []Effect{modify(ModConstruction, 0.25), action("plans against decadence")},
		Text:    "Plans that outlive the planners, for projects that take generations. Construction capacity +25%, and decadence never passes half its maximum."},

	{ID: TechPointDefense, Name: "close-in laser defense", Field: Military, SubArea: "defenses",
		Effects: []Effect{component("point defense laser")},
		Text:    "Fast-tracking lasers burn down missiles and slugs before they hit. Point defense lasers are worth 60 hit points."},
	{ID: TechMinefields, Name: "orbital minefields", Field: Military, SubArea: "defenses",
		Effects: []Effect{facility(Minefield)},
		Text:    "Clouds of smart mines deny an orbit to anyone without the codes. Minefields, which need no staff, damage enemy fleets as they arrive and are used up."},
	{ID: TechRailguns, Name: "railguns", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("railgun")},
		Text:    "Rails carry huge currents to fire slugs faster than any coilgun. Firepower 45."},
	{ID: TechReactiveArmor, Name: "reactive armor", Field: Military, SubArea: "armor",
		Effects: []Effect{component("reactive armor")},
		Text:    "Plates that blast outward to break up incoming slugs and jets. 150 hit points each."},
	{ID: TechDropletRadiators, Name: "droplet radiators", Field: Military, SubArea: "armor",
		Effects: []Effect{component("heat-sink armor")},
		Text:    "Sprays of molten droplets shed heat fast, so armor can soak up laser hits. Heat-sink armor is worth 70 hit points."},
	{ID: TechDistributedCommand, Name: "distributed command", Field: Military, SubArea: "doctrine",
		Effects: []Effect{action("distributed command")},
		Text:    "Captains act on intent rather than orders, which light lag makes stale. Blockades cost half the stability, and disloyalty of the military no longer weakens defenses."},
	{ID: TechKineticBombardment, Name: "kinetic bombardment", Field: Military, SubArea: "weapons",
		Effects: []Effect{action("orbital bombardment")},
		Text:    "Tungsten rods dropped from orbit hit like small nuclear weapons. Armed ships can bombard enemy colonies, killing garrison and civilians alike."},
	{ID: TechGroundLasers, Name: "ground-based laser batteries", Field: Military, SubArea: "defenses",
		Effects: []Effect{facility(LaserBattery)},
		Text:    "Laser arrays on the ground, powered by the grid, cover the orbits above. Planetary laser batteries can be built, with four times the firepower of a defense installation."},
	{ID: TechParticleBeams, Name: "particle beams", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("particle beam")},
		Text:    "Neutral particle beams that pierce armor and wreck electronics inside. Firepower 60."},
	{ID: TechBoronNitrideArmor, Name: "boron nitride armor", Field: Military, SubArea: "armor",
		Effects: []Effect{component("boron nitride armor")},
		Text:    "Nanotube armor that is light, hard and stands up to heat. 200 hit points each."},
	{ID: TechDeterrence, Name: "deterrence doctrine", Field: Military, SubArea: "doctrine",
		Effects: []Effect{policy("deterrence")},
		Text:    "Weapons kept to make an attack too costly to start. A deterrence policy makes aliens declare war less often if the fleet is strong enough, but sours relations."},
	{ID: TechXRayLasers, Name: "bomb-pumped X-ray lasers", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("X-ray laser warhead")},
		Text:    "A nuclear blast drives a burst of X-ray lasers at many targets at once. Firepower 70."},
	{ID: TechOrbitalFortresses, Name: "orbital fortresses", Field: Military, SubArea: "defenses",
		Effects: []Effect{facility(OrbitalFortress)},
		Text:    "Armored stations that hold an orbit against fleets and shoot down impactors. Orbital fortresses can be built."},
	{ID: TechPlasmaMagnetospheres, Name: "plasma magnetospheres", Field: Military, SubArea: "armor",
		Effects: []Effect{component("magnetic shield")},
		Text:    "A bubble of magnetized plasma around a ship deflects charged particles and slows debris. Magnetic shields are worth 120 hit points."},
	{ID: TechRelativisticWeapons, Name: "relativistic kinetic weapons", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("relativistic kill vehicle")},
		Text:    "Projectiles at a fair share of light speed strike with the energy of nuclear weapons. Relativistic kill vehicles have firepower 120."},
	{ID: TechTotalMobilization, Name: "total mobilization", Field: Military, SubArea: "doctrine",
		Effects: []Effect{policy("total mobilization")},
		Text:    "The whole economy turned to war on short notice. A total mobilization policy, only during a war, doubles ship construction speed and raises industry output at the expense of stability and consumer goods."},
}
