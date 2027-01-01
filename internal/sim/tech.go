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
	UnlockComponent                   // ship module Name
	UnlockPolicy                      // policy Name (used from M6)
	UnlockAction                      // action Name
	UnlockFaction                     // faction Name can come to power
	Modify                            // Modifier is multiplied by 1 + Value (a share: 0.1 is +10%)
)

// Modifier is a named number that technologies raise.
type Modifier uint8

const (
	ModLifeSupport    Modifier = iota // life support output
	ModIndulgences                    // indulgence output
	ModIndulgenceNeed                 // indulgences people need
	ModIndustry                       // industry points
	ModResearch                       // research points
	ModLabor                          // how fast workers change jobs
	ModFacilityCost                   // industry points of facilities
	ModShipbuilding                   // industry points spent on ships
	ModGravityStrain                  // how much gravity away from 1 g strains health
	ModSurvey                         // survey points of ships
	ModDetection                      // detection range: steps of sensorGain, not a share
	ModDrive                          // thrust and exhaust velocity of sublight drives
	ModExhaust                        // exhaust velocity of sublight drives, on top of ModDrive
	ModHullNeed                       // hulls a ship needs for its mass
	ModReactor                        // power of nuclear reactor modules
	ModSolar                          // power of solar reactor modules
	ModPowerUse                       // power that ship modules use
	ModFirepower                      // firepower of ships
	ModRelayRange                     // reach of relay modules
	ModTerraforming                   // speed of atmospheric processors
	ModWorkforce                      // share of the people who work
	ModOutdoors                       // people a world holds

	NumModifiers
)

var modifierNames = [NumModifiers]string{"life support output", "indulgence output", "indulgences needed",
	"industry", "research", "speed of changing jobs", "facility cost", "ship construction speed",
	"gravity strain", "survey speed", "detection range", "sublight drives", "exhaust velocity",
	"hulls needed", "nuclear reactor power", "solar reactor power", "power used by modules", "ship firepower", "relay module range", "terraforming speed",
	"working share", "people a world holds"}

func (m Modifier) String() string { return modifierNames[m] }

// Effect is one effect of a technology.
type Effect struct {
	Kind     EffectKind
	Facility FacilityType // UnlockFacility
	Name     string       // UnlockComponent, UnlockPolicy, UnlockAction, UnlockFaction
	Modifier Modifier     // Modify
	Value    float64      // Modify
}

// Tech is a technology. See docs/design/technology.md.
type Tech struct {
	ID      TechID
	Name    string
	Field   Field
	SubArea string // one of SubAreas[Field]
	Core    bool   // always unlocked
	Effects []Effect
	Text    string // one or two sentences for the event log
}

func facility(t FacilityType) Effect      { return Effect{Kind: UnlockFacility, Facility: t} }
func component(n string) Effect           { return Effect{Kind: UnlockComponent, Name: n} }
func policy(n string) Effect              { return Effect{Kind: UnlockPolicy, Name: n} }
func action(n string) Effect              { return Effect{Kind: UnlockAction, Name: n} }
func faction(f Faction) Effect            { return Effect{Kind: UnlockFaction, Name: f.String()} }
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

	// Added with one starting technology in every field.
	TechSpaceIndustry
	TechMassPolitics

	NumTechs
)

// Lines lists each field's technologies in order of advancement. Each
// breakthrough in a field takes the first technology of its line that is
// neither known nor missed. See docs/design/technology.md.
var Lines = [NumFields][]TechID{
	Physics: {TechEntanglementRelay, TechFusionReactor, TechFusionDrive, TechGravimetricSensors, TechWarpDrive,
		TechGasGiantHarvesting, TechSurveyTelescopes, TechPerovskiteSolar, TechRelayBandwidth, TechCompactRelays,
		TechLaserSails, TechNeutrinoDetectors, TechTunedWarpCoils, TechSuperconductors, TechGravitationalWaves,
		TechPulsedFusion, TechLongCoherence, TechAneutronicFusion, TechShapedFieldWarp, TechSolarGravitationalLens,
		TechAntimatterCatalysis, TechMagneticNozzles, TechLatticeWarp, TechAntimatterDrive, TechCasimirStorage},
	Engineering: {TechSpaceIndustry, TechOrbitalAssembly, TechLifeSupport, TechAutomatedMining, TechModularConstruction,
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
	Society: {TechMassPolitics, TechPlanetaryAdministration, TechMediaAnalytics, TechPredictivePolicing, TechPlannedEconomy,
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
	{ID: TechEntanglementRelay, Name: "entanglement relay", Field: Physics, SubArea: "FTL",
		Effects: []Effect{action("FTL communication"), component("entanglement relay"), facility(Relay)},
		Text:    "Stable entangled particle pairs carry information instantly between paired relays."},
	{ID: TechFusionReactor, Name: "fusion reactor", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModReactor, 2), modify(ModIndustry, 0.1)},
		Text:    "Magnetic confinement finally breaks even at commercial scale. Nuclear reactor modules make 3 times the power. Industry +10%."},
	{ID: TechFusionDrive, Name: "fusion drive", Field: Physics, SubArea: "propulsion",
		Effects: []Effect{component("fusion drive")},
		Text:    "A fusion plasma exhaust gives ships high thrust and high exhaust velocity."},
	{ID: TechGravimetricSensors, Name: "gravimetric sensors", Field: Physics, SubArea: "sensors",
		Effects: []Effect{modify(ModSurvey, 0.5)},
		Text:    "Instruments that weigh a world from orbit map its ores through solid rock. Survey speed +50%."},
	{ID: TechWarpDrive, Name: "warp drive", Field: Physics, SubArea: "FTL", Core: true,
		Effects: []Effect{component("warp drive"), component("warp fuel tank")},
		Text:    "The drive compresses spacetime ahead of a ship and expands it behind. Ships can leave the home system."},
	{ID: TechGasGiantHarvesting, Name: "gas giant harvesting", Field: Physics, SubArea: "energy", Core: true,
		Effects: []Effect{component("fuel scoops")},
		Text:    "Scoops in the upper atmospheres of gas and ice giants collect helium-3 for warp drives and propellant for the rest. A ship fills its own tanks there."},
	{ID: TechRelayBandwidth, Name: "multiplexed entanglement", Field: Physics, SubArea: "FTL",
		Effects: []Effect{action("indestructible relays")},
		Text:    "One relay pair carries many channels at once, and spare pairs stand by. Riots, accidents, disasters and machine uprisings no longer destroy entanglement relays on colonies."},
	{ID: TechCompactRelays, Name: "compact relays", Field: Physics, SubArea: "FTL",
		Effects: []Effect{modify(ModRelayRange, 0.5)},
		Text:    "Better pairs in the same small casing. Relay modules on ships reach 50% farther."},
	{ID: TechSurveyTelescopes, Name: "interferometric telescopes", Field: Physics, SubArea: "sensors",
		Effects: []Effect{modify(ModDetection, 1), modify(ModSurvey, 1)},
		Text:    "Linked telescopes resolve planets around nearby stars. Detection range +1, survey speed +100%."},
	{ID: TechSuperconductors, Name: "room-temperature superconductors", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModIndustry, 0.15), facility(FieldGenerator)},
		Text:    "Lossless power lines and cheap strong magnets. Industry +15%. Magnetic field generators, which shield a world from radiation, can be built."},
	{ID: TechAntimatterCatalysis, Name: "antimatter catalysis", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModIndustry, 0.3), policy("safety regulation")},
		Text:    "Traces of antimatter ignite fusion in small reactors. Industry +30%. Containment failures are catastrophic: colonies of 10 million people or more risk accidents."},

	{ID: TechOrbitalAssembly, Name: "orbital assembly", Field: Engineering, SubArea: "spacecraft", Core: true,
		Effects: []Effect{component("construction")},
		Text:    "Robotic yards in orbit build large spacecraft. Ships can carry a construction module, which builds ships and habitats wherever it is."},
	{ID: TechLifeSupport, Name: "closed-loop life support", Field: Engineering, SubArea: "habitats", Core: true,
		Effects: []Effect{component("waste recycling"), action("standard habitat"), modify(ModLifeSupport, 0.1)},
		Text:    "Air, water and food recycled for years without resupply. Life support output +10%. Waste recycling modules cut the supplies that ships use, down to none. Shipyards and construction ships can build standard habitats, weightless homes for 100 000 people in orbit."},
	{ID: TechAutomatedMining, Name: "automated mining", Field: Engineering, SubArea: "mining",
		Effects: []Effect{facility(AutomatedMine)},
		Text:    "Autonomous haulers and drills run around the clock. A colony with an automated mine has 25% more industry."},
	{ID: TechModularConstruction, Name: "modular construction", Field: Engineering, SubArea: "construction",
		Effects: []Effect{modify(ModFacilityCost, -0.2)},
		Text:    "Standard prefabricated modules speed up every project. Facilities cost 20% less."},
	{ID: TechCarbonNanotubes, Name: "carbon nanotube production", Field: Engineering, SubArea: "materials",
		Effects: []Effect{modify(ModIndustry, 0.1)},
		Text:    "Bulk nanotube fibers make lighter, stronger parts. Industry output +10%."},
	{ID: TechSpaceElevator, Name: "space elevator", Field: Engineering, SubArea: "construction",
		Effects: []Effect{action("space elevators")},
		Text:    "A tether to geostationary orbit makes lifting cargo cheap. Habitats at a world get 75% of its richness instead of half."},
	{ID: TechAsteroidCapture, Name: "asteroid capture", Field: Engineering, SubArea: "mining", Core: true,
		Effects: []Effect{action("asteroid capture"), component("tug")},
		Text:    "Ships with a tug module can tow other ships and habitats, and push asteroids and comets out of their belts. A captured rock throws out part of its own mass to move, and the water in it helps a dry world where it arrives."},
	{ID: TechMetallicHydrogen, Name: "metastable metallic hydrogen", Field: Engineering, SubArea: "materials",
		Effects: []Effect{modify(ModExhaust, 0.25)},
		Text:    "Hydrogen squeezed into a metal that stays solid at low pressure makes a fierce propellant. Exhaust velocity of sublight drives +25%."},
	{ID: TechSpinHabitats, Name: "rotating habitats", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{action("rotating habitat")},
		Text:    "A habitat spins to give the 100 000 people in it full gravity. Rotating habitats, and all later types, cause no gravity strain."},
	{ID: TechDeepDrilling, Name: "deep crust drilling", Field: Engineering, SubArea: "mining",
		Effects: []Effect{action("deep mines on rocky worlds")},
		Text:    "Boreholes reach ores tens of kilometers down. Indulgences, industry and research make 10% more on rocky worlds."},

	{ID: TechIndustrialRobotics, Name: "industrial robotics", Field: Computing, SubArea: "automation",
		Effects: []Effect{facility(AutomatedFactory), policy("safety regulation")},
		Text:    "General-purpose robots work every factory line. A colony with an automated factory has 25% more industry, but its machines may rise up."},
	{ID: TechPlanetaryNetworks, Name: "planetary data networks", Field: Computing, SubArea: "networks",
		Effects: []Effect{modify(ModResearch, 0.1)},
		Text:    "Every lab shares data with every other in real time. Research +10%."},
	{ID: TechAutomatedPower, Name: "automated power generation", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModLifeSupport, 0.1)},
		Text:    "Power plants that run themselves. Life support output +10%."},
	{ID: TechAutonomousProbes, Name: "autonomous probes", Field: Computing, SubArea: "automation",
		Effects: []Effect{component("automation")},
		Text:    "Probes that plan their own work without waiting for orders. A ship with enough automation modules for its mass needs no crew."},
	{ID: TechQuantumCryptography, Name: "quantum cryptography", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("secure communications")},
		Text:    "Eavesdropping on quantum links is detectable. The secure communications policy halves the chance of a coup, but the colonies dislike the secrecy. Uprights forbid it."},
	{ID: TechLogisticsOptimization, Name: "logistics optimization", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModLabor, 0.25)},
		Text:    "Every crane, truck and launch slot runs on one plan. Workers change jobs 25% faster."},
	{ID: TechStrongAI, Name: "strong AI", Field: Computing, SubArea: "AI",
		Effects: []Effect{modify(ModResearch, 0.5)},
		Text:    "Minds that think as well as people, and faster. Research +50%. Their goals may not stay ours: automated research labs rise up twice as often."},
	{ID: TechSelfReplicators, Name: "self-replicating machines", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModIndustry, 1), component("von Neumann")},
		Text:    "Factories that build copies of themselves. Industry +100%, and ships with a von Neumann module copy themselves from the rocks of a belt. Runaway replication is a real risk: automated factories rise up twice as often."},
	{ID: TechExocortex, Name: "exocortex implants", Field: Computing, SubArea: "networks",
		Effects: []Effect{modify(ModResearch, 0.25)},
		Text:    "Neural implants link researchers to shared memory. Research +25%."},
	{ID: TechPredictiveMaintenance, Name: "predictive maintenance", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModLifeSupport, 0.1)},
		Text:    "Machines report wear before they fail. Life support output +10%."},

	{ID: TechVerticalFarming, Name: "vertical farming", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModLifeSupport, 0.2)},
		Text:    "Stacked, lit, climate-controlled farms. Life support output +20%."},
	{ID: TechGeneTherapy, Name: "gene therapy", Field: Biology, SubArea: "medicine",
		Effects: []Effect{action("fewer deaths")},
		Text:    "Inherited diseases can be cured. Deaths -15%."},
	{ID: TechSyntheticPhotosynthesis, Name: "synthetic photosynthesis", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModLifeSupport, 0.2)},
		Text:    "Engineered catalysts turn light, water and carbon dioxide into sugar. Life support output +20%."},
	{ID: TechXenobiology, Name: "xenobiology", Field: Biology, SubArea: "xenobiology",
		Effects: []Effect{action("study alien biospheres")},
		Text:    "Methods for studying life that does not share our chemistry. Surveys from orbit can find signs of life, and colonies can study it."},
	{ID: TechCryoSuspension, Name: "cryogenic suspension", Field: Biology, SubArea: "medicine",
		Effects: []Effect{component("cryo colony"), component("cryo passenger"), component("cryo troop bay")},
		Text:    "People can sleep through long voyages. Cryo modules for colonists, passengers and troops are far lighter, and the people in them use no supplies."},
	{ID: TechArtificialWombs, Name: "artificial wombs", Field: Biology, SubArea: "genetics",
		Effects: []Effect{policy("artificial wombs")},
		Text:    "Children can be grown outside the body. A policy becomes available that keeps births from falling below half, at some cost in stability. Moralists and luddites forbid it."},
	{ID: TechTailoredCrops, Name: "tailored crops", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModLifeSupport, 0.1)},
		Text:    "Crops designed for each colony's light and soil. Life support output +10%."},
	{ID: TechAtmosphericProcessors, Name: "atmospheric processors", Field: Biology, SubArea: "terraforming", Core: true,
		Effects: []Effect{action("terraforming"), facility(Processor), component("terraformer")},
		Text:    "Microbial and chemical plants slowly change a world's air. Atmospheric processors can be built, also as ships that land on a world and work there without people."},
	{ID: TechLongevity, Name: "longevity treatments", Field: Biology, SubArea: "medicine",
		Effects: []Effect{policy("longevity treatments")},
		Text:    "Aging slows. A policy becomes available: fewer deaths, but fewer births too."},
	{ID: TechBiomining, Name: "biomining", Field: Biology, SubArea: "genetics",
		Effects: []Effect{modify(ModIndustry, 0.1)},
		Text:    "Engineered microbes leach metals from low-grade ore. Industry +10%."},

	{ID: TechPlanetaryAdministration, Name: "planetary administration", Field: Society, SubArea: "administration",
		Effects: []Effect{action("rule over distance")},
		Text:    "Rules for governing settlements beyond the home world. Worlds lose half as much loyalty to their distance from the capital."},
	{ID: TechMediaAnalytics, Name: "mass media analytics", Field: Society, SubArea: "propaganda",
		Effects: []Effect{action("calmer worlds")},
		Text:    "Public opinion can be measured, and shaped, in real time. Every world is somewhat more stable."},
	{ID: TechPredictivePolicing, Name: "predictive policing", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("predictive policing")},
		Text:    "Unrest can be forecast before it starts. Under a new policy fortifications police twice as well, but the colonies resent it. Populists forbid it."},
	{ID: TechPlannedEconomy, Name: "computational planning", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndustry, 0.1), policy("five-year plans"), faction(Technocrats)},
		Text:    "Central plans that actually add up. Industry +10%. Five-year plans can put industry before indulgences. Populists and hedonists forbid them. A new faction, the technocrats, wants experts to rule."},
	{ID: TechUniversalEducation, Name: "universal higher education", Field: Society, SubArea: "culture",
		Effects: []Effect{modify(ModResearch, 0.2)},
		Text:    "Free university for everyone. Research +20%."},
	{ID: TechBehavioralEconomics, Name: "behavioral economics", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndulgenceNeed, -0.15)},
		Text:    "Policies that work with human habits instead of against them. People need 15% fewer indulgences."},
	{ID: TechMemeticEngineering, Name: "memetic engineering", Field: Society, SubArea: "propaganda",
		Effects: []Effect{action("ties to the central government"), faction(Transhumanists)},
		Text:    "Ideas designed to spread, and to bind. Worlds lose half as much loyalty to people who were born there. A new faction, the transhumanists, wants to redesign people too."},
	{ID: TechFederalCharter, Name: "federal charter", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("federation")},
		Text:    "Colonies can share power with the capital instead of obeying it. A federation makes them more loyal and the capital less stable. Militarists forbid it."},
	{ID: TechSurveillanceState, Name: "total surveillance", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("total surveillance")},
		Text:    "Every camera, every message, every purchase, in one database. A new policy doubles the effect of policing and halves the chance of a coup, but people and colonies resent it. Populists forbid it."},
	{ID: TechCulturalPreservation, Name: "cultural preservation", Field: Society, SubArea: "culture",
		Effects: []Effect{policy("heritage programs")},
		Text:    "Colonies keep the home world's culture alive, or build their own. Heritage programs halve the growth of decadence, at some cost in stability. Transhumanists and hedonists forbid them."},

	{ID: TechKineticInterceptors, Name: "kinetic interceptors", Field: Military, SubArea: "defenses",
		Effects: []Effect{component("kinetic interceptor"), component("troop bay"), facility(Munitions)},
		Text:    "Missiles that destroy targets by impact. Ships can carry interceptors with firepower 10, which need a munitions factory to restock, and troops."},
	{ID: TechMilitaryDoctrine, Name: "space warfare doctrine", Field: Military, SubArea: "doctrine",
		Effects: []Effect{policy("standing navy")},
		Text:    "How to fight where orbits rule and orders may not arrive. A standing navy policy makes warships stronger at the expense of industry."},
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
		Text:    "Thin spaced layers vaporize debris before it reaches the hull. Each shield stops 5 damage of missiles an hour."},
	{ID: TechShapedCharges, Name: "nuclear shaped charges", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("nuclear shaped charge")},
		Text:    "Nuclear explosions focused into narrow jets of plasma. Firepower 40."},
	{ID: TechElectronicWarfare, Name: "electronic warfare", Field: Military, SubArea: "doctrine",
		Effects: []Effect{component("ECM suite")},
		Text:    "Jamming and spoofing of sensors and links. Each ECM suite in orbit cuts the damage enemy fleets still deal there by 10%, down to half."},
	{ID: TechMarineCorps, Name: "boarding doctrine", Field: Military, SubArea: "doctrine",
		Effects: []Effect{action("trained landing troops")},
		Text:    "Troops trained to seize stations and ships. Soldiers who land or board fight 50% harder."},

	{ID: TechGravityAdaptation, Name: "gravity adaptation", Field: Biology, SubArea: "medicine",
		Effects: []Effect{modify(ModGravityStrain, -0.5)},
		Text:    "Loading exercise, bone drugs and gene therapy keep bodies sound in low and high gravity. Gravity strain -50%."},

	{ID: TechPerovskiteSolar, Name: "perovskite solar cells", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModSolar, 0.25), modify(ModLifeSupport, 0.05)},
		Text:    "Cheap printed cells stacked on silicon catch more of the spectrum. Solar reactor modules make 25% more power. Life support output +5%."},
	{ID: TechLaserSails, Name: "laser sails", Field: Physics, SubArea: "propulsion",
		Effects: []Effect{facility(PropulsionLaser), component("laser sail")},
		Text:    "Banks of lasers push ships that carry a light sail. A ship with a sail saves propellant leaving or reaching a body with a propulsion laser."},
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
		Effects: []Effect{action("unlimited relay modules")},
		Text:    "Entangled pairs that stay linked for years need no bulky upkeep. Relay modules on ships reach any distance."},
	{ID: TechAneutronicFusion, Name: "aneutronic fusion", Field: Physics, SubArea: "energy",
		Effects: []Effect{modify(ModReactor, 0.5), modify(ModIndustry, 0.1)},
		Text:    "Proton-boron fusion makes almost no neutrons and turns straight into electricity. Nuclear reactor modules make 50% more power. Industry +10%."},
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
		Effects: []Effect{modify(ModIndustry, 0.25), modify(ModLifeSupport, 0.25)},
		Text:    "Nanoscale cavities store energy in vacuum forces, smoothing every grid. Industry +25%, life support output +25%."},

	{ID: TechRegolithSintering, Name: "regolith sintering", Field: Engineering, SubArea: "construction",
		Effects: []Effect{modify(ModFacilityCost, -0.1)},
		Text:    "Microwaves fuse local dust into bricks and slabs. Facilities cost 10% less."},
	{ID: TechOrbitalPrinting, Name: "in-orbit additive manufacturing", Field: Engineering, SubArea: "spacecraft",
		Effects: []Effect{modify(ModShipbuilding, 0.5)},
		Text:    "Hull structures printed in orbit, too large and thin to survive a launch. Ship construction speed +50%."},
	{ID: TechInflatableHabitats, Name: "inflatable habitats", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{action("inflatable habitat")},
		Text:    "Layered fabric modules arrive folded and open into large living space. Inflatable habitats are as good as rotating ones, for a third of the price."},
	{ID: TechMassDrivers, Name: "lunar mass drivers", Field: Engineering, SubArea: "mining",
		Effects: []Effect{action("mass drivers on airless worlds")},
		Text:    "Electromagnetic rails throw ore off airless worlds without rockets. Industry +20% on worlds under 0.1 atm."},
	{ID: TechGrapheneLaminates, Name: "graphene laminates", Field: Engineering, SubArea: "materials",
		Effects: []Effect{modify(ModIndustry, 0.2)},
		Text:    "Sheets of carbon one atom thick, stacked into light, strong, conductive parts. Industry output +20%."},
	{ID: TechKilometerTrusses, Name: "kilometer-scale trusses", Field: Engineering, SubArea: "spacecraft",
		Effects: []Effect{modify(ModHullNeed, -0.25)},
		Text:    "Robots weave trusses kilometers long, the spine of very large ships. Ships need 25% fewer hulls for their size."},
	{ID: TechAsteroidHollowing, Name: "asteroid hollowing", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{action("asteroid habitat")},
		Text:    "Asteroids and comets become shielded habitats for a million people, spun for gravity. They can only be built in belts, out of local rock and almost for free."},
	{ID: TechPlasmaOreSeparation, Name: "plasma ore separation", Field: Engineering, SubArea: "mining",
		Effects: []Effect{action("ore from ice")},
		Text:    "Ore vaporized in a plasma torch separates into pure elements by mass. Industry +50% at icy worlds and comet belts."},
	{ID: TechSelfHealingAlloys, Name: "self-healing alloys", Field: Engineering, SubArea: "materials",
		Effects: []Effect{component("self-healing hull")},
		Text:    "Metals with embedded capsules that seal cracks as they form. Ships with a self-healing hull repair themselves anywhere."},
	{ID: TechArcologies, Name: "arcologies", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{modify(ModOutdoors, 0.5)},
		Text:    "Whole cities in one sealed structure, housing, farms and factories together. Worlds hold 50% more people."},
	{ID: TechSkyhooks, Name: "rotating skyhooks", Field: Engineering, SubArea: "spacecraft",
		Effects: []Effect{modify(ModShipbuilding, 0.25)},
		Text:    "Spinning tethers in low orbit catch cargo from suborbital hops and fling it onward. Ship construction speed +25%."},
	{ID: TechOrbitalRings, Name: "orbital rings", Field: Engineering, SubArea: "construction",
		Effects: []Effect{action("orbital rings")},
		Text:    "A ring around a world, held up by its own spin, with tethers hanging to the ground. Industry +25% on worlds of 1 billion people or more."},
	{ID: TechSolarFurnaces, Name: "solar furnaces", Field: Engineering, SubArea: "mining",
		Effects: []Effect{action("solar smelting")},
		Text:    "Huge mirrors focus sunlight to melt and refine ore in place. Industry +20% where starlight is at least half of Earth's."},
	{ID: TechONeillCylinders, Name: "O'Neill cylinders", Field: Engineering, SubArea: "habitats",
		Effects: []Effect{action("O'Neill cylinder")},
		Text:    "Rotating cylinders kilometers long, with land, lakes and sky on the inside. O'Neill cylinders house 10 million people. In a belt they are made of local rock, almost for free."},
	{ID: TechDiamondoid, Name: "diamondoid structures", Field: Engineering, SubArea: "materials",
		Effects: []Effect{action("McKendree cylinder"), modify(ModIndustry, 0.5)},
		Text:    "Parts built atom by atom from diamond-like carbon. Industry +50%. McKendree cylinders, a thousand kilometers long, house 10 billion people. In a belt they are made of local rock, almost for free."},

	{ID: TechDigitalTwins, Name: "digital twins", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModFacilityCost, -0.1)},
		Text:    "Every structure is simulated before it is built and while it runs. Facilities cost 10% less."},
	{ID: TechDelayTolerantNetworking, Name: "delay-tolerant networking", Field: Computing, SubArea: "networks",
		Effects: []Effect{modify(ModRelayRange, 0.5)},
		Text:    "Networks that store data and forward it when a channel is free. Relay modules on ships reach 50% farther."},
	{ID: TechNeuromorphic, Name: "neuromorphic processors", Field: Computing, SubArea: "AI",
		Effects: []Effect{modify(ModResearch, 0.2)},
		Text:    "Chips wired like neurons run learning models at a fraction of the power. Research +20%."},
	{ID: TechSwarmRobotics, Name: "swarm robotics", Field: Computing, SubArea: "automation",
		Effects: []Effect{action("fast construction modules"), action("robot armies")},
		Text:    "Thousands of small cheap robots share work no single machine could do. Ship construction modules work twice as fast, and colonies can build robot armies and marines."},
	{ID: TechHomomorphicEncryption, Name: "homomorphic encryption", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("private data commons")},
		Text:    "Data can be computed on while it stays encrypted. The private data commons policy opens it to research (+10%), at some cost in stability. Luddites forbid it."},
	{ID: TechQuantumComputing, Name: "fault-tolerant quantum computing", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{modify(ModResearch, 0.2)},
		Text:    "Error-corrected qubits simulate molecules and materials exactly. Research +20%."},
	{ID: TechRobotScientists, Name: "robot scientists", Field: Computing, SubArea: "AI",
		Effects: []Effect{facility(AutomatedLab), policy("safety regulation")},
		Text:    "Machines form hypotheses, run experiments and read the results day and night. A colony with an automated research lab has 25% more research, but its machines may rise up."},
	{ID: TechZeroKnowledge, Name: "zero-knowledge auditing", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{policy("transparent ledgers")},
		Text:    "Proofs that accounts add up without showing the accounts. The transparent ledgers policy makes the colonies more loyal, but what comes to light costs some stability."},
	{ID: TechMolecularAssemblers, Name: "molecular assemblers", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModIndustry, 0.25)},
		Text:    "Machines that place molecules one at a time build almost anything from feedstock. Industry +25%."},
	{ID: TechQuantumInternet, Name: "quantum internet", Field: Computing, SubArea: "networks",
		Effects: []Effect{action("shared quantum research")},
		Text:    "Quantum computers linked by entanglement work as one. Research +2% for each colony in contact other than the capital, up to +20%."},
	{ID: TechSwarmIntelligence, Name: "swarm intelligence", Field: Computing, SubArea: "networks",
		Effects: []Effect{modify(ModFirepower, 0.25)},
		Text:    "Simple machines that follow simple rules act together with purpose. Ship firepower +25%."},
	{ID: TechBrainEmulation, Name: "whole-brain emulation", Field: Computing, SubArea: "AI",
		Effects: []Effect{policy("uploaded minds")},
		Text:    "A scanned brain runs as software. The uploaded minds policy cuts deaths by 25% and adds 10% to the working share, at some cost in stability: many hold that a copy is no person. Moralists and luddites forbid it."},
	{ID: TechAlgorithmicAdministration, Name: "algorithmic administration", Field: Computing, SubArea: "AI",
		Effects: []Effect{policy("AI ministers"), modify(ModLabor, 0.5), faction(Algocrats)},
		Text:    "Software drafts budgets and rules faster than any ministry. Workers change jobs 50% faster. The AI ministers policy adds 10% to industry and research, but few people like to be ruled by machines. Moralists and luddites forbid it. A new faction, the algocrats, wants machines to rule."},
	{ID: TechCryptanalysis, Name: "post-quantum cryptanalysis", Field: Computing, SubArea: "cryptography",
		Effects: []Effect{action("codebreaking")},
		Text:    "Old ciphers fall to quantum attacks, and alien ones too. Firepower +20% against alien fleets, and their targets and arrival dates are known when they set out."},
	{ID: TechReversibleComputing, Name: "reversible computing", Field: Computing, SubArea: "automation",
		Effects: []Effect{modify(ModPowerUse, -0.25), modify(ModResearch, 0.1)},
		Text:    "Logic that erases nothing wastes almost no heat. Ship modules use 25% less power. Research +10%."},

	{ID: TechPrecisionFermentation, Name: "precision fermentation", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModLifeSupport, 0.1), action("food without sunlight")},
		Text:    "Engineered yeasts brew proteins and fats in vats. Life support output +10%, and volcanic winters do not make life support harder."},
	{ID: TechGeneDrives, Name: "gene drives", Field: Biology, SubArea: "genetics",
		Effects: []Effect{action("harmless use of biospheres")},
		Text:    "Genes that spread through a whole wild population in a few generations. Exploited biospheres give twice as much, and exploiting them costs no stability."},
	{ID: TechCulturedMeat, Name: "cultured meat", Field: Biology, SubArea: "agriculture",
		Effects: []Effect{modify(ModIndulgences, 0.2)},
		Text:    "Animal cells grown in bioreactors instead of animals. Indulgence output +20%."},
	{ID: TechRadioprotectiveGenes, Name: "radioprotective genes", Field: Biology, SubArea: "genetics",
		Effects: []Effect{action("radiation resistance")},
		Text:    "Genes borrowed from tardigrades help cells repair radiation damage. Radiation costs neither habitability nor health."},
	{ID: TechPrintedOrgans, Name: "printed organs", Field: Biology, SubArea: "medicine",
		Effects: []Effect{action("fewer deaths")},
		Text:    "Replacement organs printed from a patient's own cells. Deaths -15%."},
	{ID: TechXenoproteins, Name: "xenoprotein chemistry", Field: Biology, SubArea: "xenobiology",
		Effects: []Effect{modify(ModLifeSupport, 0.1)},
		Text:    "Alien biomass broken down and rebuilt into food we can eat. Life support output +10%."},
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
		Effects: []Effect{modify(ModLifeSupport, 0.1), modify(ModOutdoors, 0.25)},
		Text:    "Designed communities of fungi, microbes and worms build fertile soil fast. Life support output +10%, and worlds hold 25% more people."},
	{ID: TechPantropy, Name: "pantropy", Field: Biology, SubArea: "genetics",
		Effects: []Effect{modify(ModGravityStrain, -0.25), action("wider bounds of livable gravity and pressure")},
		Text:    "People adapted by design to the worlds they live on. Gravity strain -25%, and people can live in the open at 0.03 to 3 g and 0.05 to 8 atm."},
	{ID: TechBiosphereDesign, Name: "biosphere design", Field: Biology, SubArea: "terraforming",
		Effects: []Effect{modify(ModTerraforming, 1)},
		Text:    "Whole ecosystems planned species by species for a world's climate. Terraforming speed +100%."},
	{ID: TechAlienSymbiosis, Name: "alien symbiosis", Field: Biology, SubArea: "xenobiology",
		Effects: []Effect{policy("alien symbionts")},
		Text:    "Alien organisms that can live with us, and in us, to mutual benefit. A policy becomes available for colonies on living worlds: more births and easier life support, at some cost in stability. Moralists, xenophobes and luddites forbid it."},
	{ID: TechNegligibleSenescence, Name: "negligible senescence", Field: Biology, SubArea: "medicine",
		Effects: []Effect{policy("ageless citizens")},
		Text:    "Aging stops. Careers, families and inheritance change beyond recognition. A policy becomes available: far fewer deaths, half the births. Moralists and luddites forbid it."},

	{ID: TechDigitalGovernment, Name: "digital government", Field: Society, SubArea: "administration",
		Effects: []Effect{modify(ModLabor, 0.25), action("short memories"), faction(Uprights)},
		Text:    "Every permit, vote and record online, for every colony at once. Workers change jobs 25% faster, and coups, denied demands and conquests are forgotten twice as fast. With open records comes a new faction, the uprights, who hate corruption."},
	{ID: TechCitizensAssemblies, Name: "citizens' assemblies", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("citizens' assemblies")},
		Text:    "Randomly chosen citizens deliberate and decide hard questions. A new policy makes every world more stable and more loyal, but workers change jobs more slowly. Militarists, technocrats and algocrats forbid it."},
	{ID: TechBasicIncome, Name: "universal basic income", Field: Society, SubArea: "economics",
		Effects: []Effect{policy("basic income")},
		Text:    "Everyone gets enough to live on, working or not. A new policy makes every world more stable, but people want more indulgences and work less. Militarists forbid it."},
	{ID: TechRestorativeJustice, Name: "restorative justice", Field: Society, SubArea: "policing",
		Effects: []Effect{action("riots without damage")},
		Text:    "Offenders repair the harm they did instead of only serving time. Riots destroy no facilities, and stability recovers twice as fast."},
	{ID: TechPredictionMarkets, Name: "prediction markets", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndustry, 0.15)},
		Text:    "Bets on outcomes forecast better than experts, and planners listen. Industry +15%."},
	{ID: TechInterstellarLaw, Name: "interstellar law", Field: Society, SubArea: "administration",
		Effects: []Effect{action("lawful wars")},
		Text:    "One legal code for worlds years apart by light and days apart by warp. Declaring war costs half the relation, and others accept peace sooner."},
	{ID: TechFrontierMythology, Name: "frontier mythology", Field: Society, SubArea: "culture",
		Effects: []Effect{policy("frontier myth")},
		Text:    "Stories of the first settlers give young colonies a past of their own. Under a new policy small colonies have 50% more births, but all worlds feel less bound to the central government."},
	{ID: TechSocialCredit, Name: "social credit", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("social credit")},
		Text:    "Every citizen scored, every score with consequences. A new policy makes every world more stable and the colonies much less loyal. Populists and hedonists forbid it."},
	{ID: TechNarrativeWarfare, Name: "narrative warfare", Field: Society, SubArea: "propaganda",
		Effects: []Effect{action("narrative diplomacy")},
		Text:    "Stories aimed at another state's people, to turn them in our favor. Relations with other states settle 15 points higher."},
	{ID: TechCharteredCompanies, Name: "chartered companies", Field: Society, SubArea: "economics",
		Effects: []Effect{policy("chartered companies")},
		Text:    "Private companies licensed to settle and run whole worlds. Under a new policy industry outside the capital makes 25% more, but the colonies become less loyal. Uprights forbid it."},
	{ID: TechLiquidDemocracy, Name: "liquid democracy", Field: Society, SubArea: "administration",
		Effects: []Effect{policy("liquid democracy")},
		Text:    "Citizens vote directly or hand their vote to someone they trust, issue by issue. Under a new policy a world loses half as much loyalty when another faction than in the central government is in power there, at some cost in stability. Militarists and algocrats forbid it."},
	{ID: TechXenosociology, Name: "xenosociology", Field: Society, SubArea: "culture",
		Effects: []Effect{action("contact protocols")},
		Text:    "Theory and drills for meeting minds that do not think like ours. New contacts start 20 points friendlier, and we know the traits of a species at first sight."},
	{ID: TechNeuralPrivacy, Name: "neural privacy law", Field: Society, SubArea: "policing",
		Effects: []Effect{policy("cognitive liberty")},
		Text:    "Laws on who may read or change a mind, now that implants and scans can. A new policy makes every world more stable and more loyal, but rules out total surveillance and social credit. Militarists forbid it."},
	{ID: TechPostScarcity, Name: "post-scarcity economics", Field: Society, SubArea: "economics",
		Effects: []Effect{modify(ModIndustry, 0.25), modify(ModIndulgences, 0.5)},
		Text:    "Economics for when machines make most things nearly free. Industry +25%, indulgence output +50%."},
	{ID: TechCenturyPlanning, Name: "century planning", Field: Society, SubArea: "administration",
		Effects: []Effect{modify(ModFacilityCost, -0.2), action("plans against decadence")},
		Text:    "Plans that outlive the planners, for projects that take generations. Facilities cost 20% less, and decadence never passes half its maximum."},

	{ID: TechPointDefense, Name: "close-in laser defense", Field: Military, SubArea: "defenses",
		Effects: []Effect{component("point defense laser")},
		Text:    "Fast-tracking lasers burn down missiles before they hit. Each point defense laser stops 8 damage of missiles an hour."},
	{ID: TechMinefields, Name: "orbital minefields", Field: Military, SubArea: "defenses",
		Effects: []Effect{action("orbital minefields")},
		Text:    "Clouds of smart mines deny an orbit to anyone without the codes. An enemy fleet that arrives at a colony with fortifications takes 250 damage."},
	{ID: TechRailguns, Name: "railguns", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("railgun")},
		Text:    "Rails carry huge currents to fire slugs faster than any coilgun. Firepower 45."},
	{ID: TechReactiveArmor, Name: "reactive armor", Field: Military, SubArea: "armor",
		Effects: []Effect{component("reactive armor")},
		Text:    "Plates that blast outward to break up incoming slugs and jets. 150 hit points each."},
	{ID: TechDropletRadiators, Name: "droplet radiators", Field: Military, SubArea: "armor",
		Effects: []Effect{component("heat-sink armor")},
		Text:    "Sprays of molten droplets shed heat fast, so armor can soak up laser hits. Heat-sink armor is worth 175 hit points."},
	{ID: TechDistributedCommand, Name: "distributed command", Field: Military, SubArea: "doctrine",
		Effects: []Effect{action("distributed command")},
		Text:    "Captains act on intent rather than orders, which may never reach them. Blockades cost half the stability."},
	{ID: TechKineticBombardment, Name: "kinetic bombardment", Field: Military, SubArea: "weapons",
		Effects: []Effect{action("heavier orbital bombardment")},
		Text:    "Tungsten rods dropped from orbit hit like small nuclear weapons. Bombardment by armed ships does twice the damage."},
	{ID: TechGroundLasers, Name: "ground-based laser batteries", Field: Military, SubArea: "defenses",
		Effects: []Effect{facility(DefenseLaser)},
		Text:    "Laser arrays on the ground, powered by the grid, cover the orbits above. Defense lasers can be built, with firepower 500 and 5 000 hit points."},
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
		Effects: []Effect{component("X-ray laser missile")},
		Text:    "A nuclear blast drives a burst of X-ray lasers at many targets at once. Firepower 70."},
	{ID: TechOrbitalFortresses, Name: "orbital fortresses", Field: Military, SubArea: "defenses",
		Effects: []Effect{action("orbital fortresses")},
		Text:    "Armored stations that hold an orbit against fleets and shoot down impactors. Defense lasers have 3 times the firepower and hit points, and almost always stop impactors."},
	{ID: TechPlasmaMagnetospheres, Name: "plasma magnetospheres", Field: Military, SubArea: "armor",
		Effects: []Effect{component("magnetic shield")},
		Text:    "A bubble of magnetized plasma around a ship slows debris and throws missiles off course. Each magnetic shield stops 15 damage of missiles an hour."},
	{ID: TechRelativisticWeapons, Name: "relativistic kinetic weapons", Field: Military, SubArea: "weapons",
		Effects: []Effect{component("relativistic kill vehicle")},
		Text:    "Projectiles at a fair share of light speed strike with the energy of nuclear weapons. Relativistic kill vehicles have firepower 120."},
	{ID: TechTotalMobilization, Name: "total mobilization", Field: Military, SubArea: "doctrine",
		Effects: []Effect{policy("total mobilization")},
		Text:    "The whole economy turned to war on short notice. A total mobilization policy, only during a war, doubles ship construction speed and raises industry at the expense of stability and indulgences. Hedonists forbid it."},

	{ID: TechSpaceIndustry, Name: "space industry", Field: Engineering, SubArea: "spacecraft",
		Effects: []Effect{component("survey"), component("colony"), component("passenger"), component("nuclear thermal rocket"),
			component("propellant tank"), component("solar reactor"), component("nuclear reactor"), component("hull"),
			component("supply store"), component("crew quarters"), component("cargo hold"), component("refueling"), facility(Shipyard), facility(Refinery), facility(Fortifications)},
		Text: "Shipyards, fuel refineries and nuclear rockets: what it takes to leave the home world. All basic ship modules can be built, and fortifications."},
	{ID: TechMassPolitics, Name: "mass politics", Field: Society, SubArea: "administration",
		Effects: []Effect{faction(Populists), faction(Militarists), faction(Moralists)},
		Text:    "Whoever moves the masses governs. Populists, militarists and moralists compete for power on every world."},
}
