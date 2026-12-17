package sim

// Difficulty is a three-step difficulty setting. The zero value is normal,
// so old saves keep normal.
type Difficulty uint8

const (
	DifficultyNormal Difficulty = iota
	DifficultyLow
	DifficultyHigh

	NumDifficulties
)

// Names of the steps per setting (docs/settings.md#difficulty).
var (
	UnrestNames = [NumDifficulties]string{"normal", "low", "high"}
	AlienNames  = [NumDifficulties]string{"normal", "passive", "aggressive"}
)

// Difficulty factors.
var (
	unrestFactors  = [NumDifficulties]float64{1, 0.5, 1.5} // on the negative stability parts
	declareFactors = [NumDifficulties]float64{1, 0, 2}     // on aliens' chance to declare war
	fleetFactors   = [NumDifficulties]float64{1, 0.5, 1.5} // on aliens' fleet building in war
)
