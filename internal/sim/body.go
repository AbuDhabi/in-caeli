package sim

// BodyID identifies a body. It is the body's index in World.Bodies.
type BodyID int32

// NoBody is the parent of a system's primary star.
const NoBody BodyID = -1

// BodyKind is the type of a body.
type BodyKind uint8

const (
	KindStar BodyKind = iota
	KindDwarfPlanet
	KindRocky
	KindSuperEarth
	KindSubNeptune
	KindIcyWorld
	KindIceGiant
	KindGasGiant
	KindAsteroidBelt
	KindCometBelt
)

var kindNames = [...]string{"star", "dwarf planet", "rocky", "super-Earth", "sub-Neptune",
	"icy world", "ice giant", "gas giant", "asteroid belt", "comet belt"}

func (k BodyKind) String() string { return kindNames[k] }

// IsBelt reports whether k is a belt. Belts are single objects with a width.
func (k BodyKind) IsBelt() bool { return k == KindAsteroidBelt || k == KindCometBelt }

// IsGiant reports whether k is a gas or ice giant.
func (k BodyKind) IsGiant() bool { return k == KindGasGiant || k == KindIceGiant }

// IsSolid reports whether bodies of kind k have a surface to stand on.
func (k BodyKind) IsSolid() bool {
	switch k {
	case KindDwarfPlanet, KindRocky, KindSuperEarth, KindIcyWorld:
		return true
	}
	return false
}

// TypicalRichness returns the richness of an average body of kind k, which
// can be told from afar.
func (k BodyKind) TypicalRichness() float64 {
	switch k {
	case KindStar:
		return 0
	case KindRocky, KindSuperEarth, KindAsteroidBelt:
		return 1
	case KindDwarfPlanet:
		return 0.75
	}
	return 0.5
}

// Atmosphere is a surface pressure class.
type Atmosphere uint8

const (
	AtmNone Atmosphere = iota
	AtmTrace
	AtmThin
	AtmEarthlike
	AtmThick
	AtmCrushing
)

var atmNames = [...]string{"none", "trace", "thin", "Earth-like", "thick", "crushing"}

func (a Atmosphere) String() string { return atmNames[a] }

// Hydrosphere is the state of a body's water.
type Hydrosphere uint8

const (
	HydroNone Hydrosphere = iota
	HydroIce
	HydroOceans
	HydroSubsurface
)

var hydroNames = [...]string{"none", "ice", "oceans", "subsurface ocean"}

func (h Hydrosphere) String() string { return hydroNames[h] }

// Body is a star, planet, moon or belt.
type Body struct {
	ID     BodyID
	Name   string
	Kind   BodyKind
	Parent BodyID // NoBody for the primary star
	System SystemID
	Mass   float64 // kg; 0 for belts
	Radius float64 // m; 0 for belts
	Orbit  Orbit   // around Parent
	Star   *Star   `json:",omitempty"` // stars only

	Temperature   float64 // K; stars: effective temperature, others: mean surface
	Atmosphere    Atmosphere
	Pressure      float64 // surface pressure, Pa
	Composition   string  // atmosphere label, such as "N₂-O₂"
	Oxygen        float64 // in its air, as a share of Earth's, 0 to 1
	Greenhouse    float64 // greenhouse strength added to that of natural air, which is 1
	Hydrosphere   Hydrosphere
	Water         float64 // share of the surface under water or ice, 0 to 1
	TidallyLocked bool
	MagneticField bool       // a natural field; see NaturalField
	Habitability  int        // 0 to 100, for humans
	Biosphere     int        // life level, see docs/design/life.md
	Life          *Life      // nil for level 0
	Anomaly       string     // odd chemistry seen from afar, "" for none; may have an abiotic cause
	BeltWidth     float64    // m; belts only
	Richness      float64    // output of industry and mines per unit of work; 1 is typical of rocky worlds
	Terraform     *Terraform `json:",omitempty"` // nil until terraforming changes the body
}
