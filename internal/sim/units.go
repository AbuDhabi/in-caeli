package sim

// Physical constants. Values and names follow docs/architecture.md.
const (
	AU              = 1.495978707e11     // m
	LightYear       = 9.4607304725808e15 // m
	SpeedOfLight    = 299792458          // m/s
	G               = 6.67430e-11        // m³/(kg·s²)
	SolarMass       = 1.98847e30         // kg
	SolarGM         = 1.32712440018e20   // m³/s²; prefer over G*SolarMass, GM is known more precisely
	SolarRadius     = 6.957e8            // m
	SolarLuminosity = 3.828e26           // W
	EarthMass       = 5.9722e24          // kg
	EarthRadius     = 6.371e6            // m
)
