package sim

import (
	"fmt"
	"math"
	"slices"
)

// SystemID identifies a star system. It is the index in World.Systems.
type SystemID int32

// GalaxyShape is the layout of systems on the galaxy map.
type GalaxyShape uint8

const (
	ShapeDisk GalaxyShape = iota
	ShapeSpiral
	ShapeCluster
	ShapeRing

	NumShapes
)

var shapeNames = [NumShapes]string{"disk", "spiral", "cluster", "ring"}

func (s GalaxyShape) String() string { return shapeNames[s] }

// Density is the typical distance between neighbor systems.
type Density uint8

const (
	Sparse Density = iota
	NormalDensity
	Dense

	NumDensities
)

var densityNames = [NumDensities]string{"sparse", "normal", "dense"}

func (d Density) String() string { return densityNames[d] }

// Era holds the galaxy settings that shape stars and planets.
type Era struct {
	Age   GalaxyAge
	Metal Metallicity
}

// GalaxyAge is the galaxy.age setting. The zero value is normal, so old
// saves keep normal.
type GalaxyAge uint8

const (
	AgeNormal GalaxyAge = iota
	AgeYoung
	AgeOld

	NumGalaxyAges
)

var ageNames = [NumGalaxyAges]string{"normal", "young", "old"}

func (a GalaxyAge) String() string { return ageNames[a] }

// Metallicity is the galaxy.metallicity setting. The zero value is normal.
type Metallicity uint8

const (
	MetalNormal Metallicity = iota
	MetalLow
	MetalHigh

	NumMetallicities
)

var metalNames = [NumMetallicities]string{"normal", "low", "high"}

func (m Metallicity) String() string { return metalNames[m] }

// Spacing returns the typical nearest-neighbor distance, ly.
func (d Density) Spacing() float64 { return [NumDensities]float64{10, 6, 4}[d] }

// StarSummary is what the star step says about a star, for the galaxy map
// and observation.
type StarSummary struct {
	Stage       StarStage
	Class       StarClass
	Subclass    int
	Mass        float64 // kg
	Luminosity  float64 // W
	Temperature float64 // K
}

// System is a star system on the galaxy map.
type System struct {
	ID         SystemID
	Name       string
	X, Y       float64 // ly, galaxy frame
	Star       StarSummary
	Companion  *StarSummary // nil without one
	Separation float64      // m, companion separation

	Generated bool   // bodies exist in World.Bodies
	FirstBody BodyID // bodies FirstBody to FirstBody+NumBodies-1
	NumBodies int
	Visited   bool // a player ship or colony has been here
	Detected  bool // seen by the player's observatories
	Resolved  bool // companion seen as a separate star
}

// StarBody returns the system's primary star body, or NoBody before it is
// generated.
func (s *System) StarBody() BodyID {
	if !s.Generated {
		return NoBody
	}
	return s.FirstBody
}

// GenerateSystem makes the bodies of a system that is not generated yet,
// with IDs counted from 0 inside the system. Package gen sets it; sim does
// not import gen.
var GenerateSystem func(w *World, id SystemID) []Body

// EnsureSystem generates system id's bodies if they do not exist yet. Bodies
// generate from the seed alone, so the order systems are generated in
// changes their IDs but not their contents.
func (w *World) EnsureSystem(id SystemID) error {
	if id < 0 || int(id) >= len(w.Systems) {
		return fmt.Errorf("no system %d", id)
	}
	sys := &w.Systems[id]
	if sys.Generated {
		return nil
	}
	if GenerateSystem == nil {
		return fmt.Errorf("cannot generate %s", sys.Name)
	}
	bs := GenerateSystem(w, id)
	first := BodyID(len(w.Bodies))
	for _, b := range bs {
		b.ID += first
		if b.Parent != NoBody {
			b.Parent += first
		}
		b.System = id
		if w.Research.Known[TechRadioprotectiveGenes] {
			w.rateBody(&b)
		}
		w.Bodies = append(w.Bodies, b)
		if len(w.Surveys) > 0 {
			w.Surveys = append(w.Surveys, Survey{Level: Observed})
			w.updateLife(b.ID)
		}
	}
	sys.Generated, sys.FirstBody, sys.NumBodies = true, first, len(bs)
	for i := range bs {
		b := &w.Bodies[int(first)+i]
		for j := range w.Polities {
			if p := &w.Polities[j]; p.Level >= 4 && p.HomeSystem == id && b.Biosphere == p.Level {
				p.Home = b.ID
			}
		}
	}
	for i := range w.Polities {
		if p := &w.Polities[i]; p.Level >= 4 && slices.Contains(p.Systems, id) {
			w.settleAliens(p, id)
		}
	}
	return nil
}

// SystemOf returns the system body b belongs to.
func (w *World) SystemOf(b BodyID) SystemID { return w.Bodies[b].System }

// HomeSystem returns the system of the home world.
func (w *World) HomeSystem() SystemID { return w.SystemOf(w.Home) }

// GalaxyPosition returns the galaxy-frame position of system id, ly. A
// world without a galaxy has its one system at the origin.
func (w *World) GalaxyPosition(id SystemID) (x, y float64) {
	if int(id) < len(w.Systems) {
		return w.Systems[id].X, w.Systems[id].Y
	}
	return 0, 0
}

// SystemDistance returns the distance between two systems, ly.
func (w *World) SystemDistance(a, b SystemID) float64 {
	ax, ay := w.GalaxyPosition(a)
	bx, by := w.GalaxyPosition(b)
	return math.Hypot(ax-bx, ay-by)
}

// WarpLimit returns the radius around system id's star inside which warp
// drives do not work, m: 2 AU times the square root of the star's mass in
// solar masses (docs/design/ships.md#ftl-travel).
func (w *World) WarpLimit(id SystemID) float64 {
	m := SolarMass
	if int(id) < len(w.Systems) {
		m = w.Systems[id].Star.Mass
	}
	return warpLimitAU * AU * math.Sqrt(m/SolarMass)
}

const warpLimitAU = 2 // AU at one solar mass; tuning constant

// Observation, see docs/design/galaxy.md#observation.
const (
	startSensitivity = 1e-6               // L☉/ly², faintest apparent brightness detected
	startResolution  = 4.848e-6           // rad, 1 arcsecond
	sensorGain       = 3.1622776601683795 // √10 per step of detection range
)

// Sensitivity returns the faintest apparent brightness the player detects,
// L☉/ly², and the finest angle they resolve, rad.
func (w *World) Sensitivity() (brightness, resolution float64) {
	gain := math.Pow(sensorGain, w.detectionSteps())
	return startSensitivity / gain, startResolution / gain
}

// detectionSteps returns the steps of detection range known technologies add.
func (w *World) detectionSteps() float64 { return w.Modifier(ModDetection) - 1 }

// observatories returns the galaxy positions the player observes from:
// systems with a player colony and ships with survey instruments.
func (w *World) observatories() [][2]float64 {
	var ps [][2]float64
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 {
			x, y := w.GalaxyPosition(w.SystemOf(c.Body))
			ps = append(ps, [2]float64{x, y})
		}
	}
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Stats.Survey > 0 {
			p := w.ShipPlace(s, w.Time)
			ps = append(ps, [2]float64{p.GX, p.GY})
		}
	}
	return ps
}

// observe detects systems bright enough to see and resolves companions far
// enough apart. Detected systems stay known. It runs monthly.
func (w *World) observe() {
	sens, res := w.Sensitivity()
	obs := w.observatories()
	for i := range w.Systems {
		s := &w.Systems[i]
		if s.Detected && (s.Companion == nil || s.Resolved) {
			continue
		}
		d := math.Inf(1)
		for _, o := range obs {
			d = min(d, math.Hypot(s.X-o[0], s.Y-o[1]))
		}
		if d == 0 || s.Star.Luminosity/SolarLuminosity/(d*d) >= sens {
			s.Detected = true
		}
		if s.Detected && s.Companion != nil && (d == 0 || s.Separation/(d*LightYear) >= res) {
			s.Resolved = true
		}
	}
}

// Observe runs the observation step now, for a new game.
func (w *World) Observe() { w.observe() }
