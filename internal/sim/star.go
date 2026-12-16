package sim

import "fmt"

// StarStage is a star's evolutionary stage.
type StarStage uint8

const (
	MainSequence StarStage = iota
	WhiteDwarf
	BrownDwarf
	Giant
	NeutronStar
	BlackHole
)

// StarClass is a spectral class of a main-sequence star or giant.
type StarClass uint8

const (
	ClassO StarClass = iota
	ClassB
	ClassA
	ClassF
	ClassG
	ClassK
	ClassM
)

func (c StarClass) String() string { return string("OBAFGKM"[c]) }

// Star holds the stellar values of a star body. Mass and radius are on the Body.
type Star struct {
	Stage          StarStage
	Class          StarClass // main sequence and giants only
	Subclass       int       // 0 hottest to 9 coolest; main sequence and giants only
	Luminosity     float64   // W
	Age            float64   // s
	Lifetime       float64   // main-sequence lifetime, s; of the progenitor for evolved stars
	Metallicity    float64   // [Fe/H], dex
	ProgenitorMass float64   // kg; giants and white dwarfs only
}

// Spectral returns the display classification, such as "G2V".
func (s *Star) Spectral(temperature float64) string {
	switch s.Stage {
	case MainSequence:
		return fmt.Sprintf("%v%dV", s.Class, s.Subclass)
	case Giant:
		return fmt.Sprintf("%v%dIII", s.Class, s.Subclass)
	case WhiteDwarf:
		return "D"
	case BrownDwarf:
		switch {
		case temperature >= 1300:
			return "L"
		case temperature >= 550:
			return "T"
		}
		return "Y"
	case NeutronStar:
		return "neutron star"
	}
	return "black hole"
}
