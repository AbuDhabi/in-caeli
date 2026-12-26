package sim

import (
	"math"
	"slices"
)

// FacilityType is a kind of facility.
type FacilityType uint8

// The facilities. A colony has each of them or not; see
// docs/design/economy.md#facilities.
const (
	Relay FacilityType = iota
	Shipyard
	Refinery
	Fortifications
	Processor      // changes the air
	FieldGenerator // shields the world from radiation
	PropulsionLaser
	AutomatedMine
	AutomatedLab
	AutomatedFactory
	DefenseLaser
	Munitions

	NumFacilityTypes
)

// FacilityInfo describes a facility type.
type FacilityInfo struct {
	Name      string
	Points    float64 // industry points to build it
	Planetary bool    // works on a whole world: stands only on the surface, and costs Points per Earth's area
}

// Dangerous reports whether the machines of facility type t can rise up.
func (t FacilityType) Dangerous() bool {
	return slices.ContainsFunc(uprisingSources[:], func(u uprisingSource) bool { return u.Facility == t })
}

// Facilities is the facility table, indexed by FacilityType.
var Facilities = [NumFacilityTypes]FacilityInfo{
	Relay:            {Name: "entanglement relay", Points: 3e3},
	Shipyard:         {Name: "shipyard", Points: 5e4},
	Refinery:         {Name: "fuel refinery", Points: 2e4},
	Fortifications:   {Name: "fortifications", Points: 3e4},
	Processor:        {Name: "atmospheric processor", Points: 2e5, Planetary: true},
	FieldGenerator:   {Name: "magnetic field generator", Points: 1e6, Planetary: true},
	PropulsionLaser:  {Name: "propulsion laser", Points: 1e5},
	AutomatedMine:    {Name: "automated mine", Points: 5e4},
	AutomatedLab:     {Name: "automated research lab", Points: 1e5},
	AutomatedFactory: {Name: "automated factory", Points: 1e5},
	DefenseLaser:     {Name: "defense laser", Points: 6e4},
	Munitions:        {Name: "munitions factory", Points: 3e4},
}

func (f FacilityType) String() string { return Facilities[f].Name }

// Has reports whether colony c has facility t.
func (c *Colony) Has(t FacilityType) bool { return c.Facilities[t] }

// FacilityCount returns how many facilities colony c has.
func (c *Colony) FacilityCount() int {
	n := 0
	for _, has := range c.Facilities {
		if has {
			n++
		}
	}
	return n
}

// breakable reports whether riots, accidents, disasters and uprisings can
// destroy facilities of type t.
func (w *World) breakable(t FacilityType) bool {
	return t != Relay || !w.Research.Known[TechRelayBandwidth]
}

// wreck destroys each of c's facilities with the given chance.
func (w *World) wreck(c *Colony, chance float64) {
	r := w.rand()
	for t, has := range c.Facilities {
		if has && w.breakable(FacilityType(t)) && r.Float64() < chance {
			c.Facilities[t] = false
		}
	}
}

// wreckOne destroys a random facility of c with the given chance, and
// returns which; ok is false if none fell.
func (w *World) wreckOne(c *Colony, chance float64) (t FacilityType, ok bool) {
	r, n := w.rand(), 0
	for t, has := range c.Facilities {
		if has && w.breakable(FacilityType(t)) {
			n++
		}
	}
	if n == 0 || r.Float64() >= chance {
		return 0, false
	}
	k := r.IntN(n)
	for t, has := range c.Facilities {
		if !has || !w.breakable(FacilityType(t)) {
			continue
		}
		if k == 0 {
			c.Facilities[t] = false
			return FacilityType(t), true
		}
		k--
	}
	return 0, false
}

// area returns b's surface over Earth's.
func (b *Body) area() float64 { return math.Pow(b.Radius/EarthRadius, 2) }
