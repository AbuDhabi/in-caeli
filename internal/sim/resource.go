package sim

// Resource is a raw resource or a processed good. Amounts are in tonnes.
type Resource uint8

const (
	// Raw resources.
	Metals Resource = iota
	Silicates
	Volatiles
	RareElements
	Fissiles
	Helium3
	Biomass
	// Processed goods. Facilities that make goods run in this order, so
	// components exist before consumer goods are made from them.
	Food
	Alloys
	Components
	Electronics
	Propellant
	ConsumerGoods

	NumResources
)

var resourceNames = [NumResources]string{"metals", "silicates", "volatiles", "rare elements",
	"fissiles", "helium-3", "biomass", "food", "alloys", "components", "electronics",
	"propellant", "consumer goods"}

func (r Resource) String() string { return resourceNames[r] }

// IsRaw reports whether r is mined.
func (r Resource) IsRaw() bool { return r <= Biomass }

// Stockpile holds an amount of each resource, t.
type Stockpile [NumResources]float64

// Add adds amount (t, not negative) of r.
func (s *Stockpile) Add(r Resource, amount float64) { s[r] += amount }

// Take removes up to amount (t) of r and returns the amount actually taken.
// The stockpile never goes negative.
func (s *Stockpile) Take(r Resource, amount float64) float64 {
	t := min(max(amount, 0), s[r])
	s[r] -= t
	return t
}

// yields reports whether raw resource r can be got from body b. Bodies
// never run out; their richness sets how much work it takes.
func (b *Body) yields(r Resource) bool {
	switch b.Kind {
	case KindDwarfPlanet, KindRocky, KindSuperEarth:
		// Helium-3 collects from the solar wind where no air stops it.
		return r <= Fissiles || r == Helium3 && b.Atmosphere == AtmNone
	case KindIcyWorld:
		return r <= Volatiles
	case KindSubNeptune, KindCometBelt:
		return r == Volatiles
	case KindGasGiant, KindIceGiant:
		return r == Volatiles || r == Helium3
	case KindAsteroidBelt:
		return r == Metals || r == Silicates || r == RareElements
	}
	return false
}

// Total returns the sum of all resources, in t.
func (s *Stockpile) Total() float64 {
	t := 0.0
	for _, v := range s {
		t += v
	}
	return t
}
