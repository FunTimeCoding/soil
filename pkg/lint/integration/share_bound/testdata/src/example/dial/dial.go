package dial

// golint:fixture stray_constant
const (
	// Past the bound, each a shape a real tree produces: a share holding its
	// own reciprocal, a ratio of two durations, and a multiplier on a weight.
	SampledShare     = 5
	LoadSecondsShare = 39.0 / 33.0
	CrateWeightShare = 2.6

	// At or under the bound, so a share by its own meaning.
	ReturnedShare = 0.4
	WholeShare    = 1.0
	ThirdShare    = 2.0 / 3
	EmptyShare    = 0.0

	// Share is not the last word, so the name does not claim a fraction.
	OpenShareDays   = 7
	ShareLimitCount = 12

	// Words that bound nothing, each free to exceed one.
	LoadSecondsRatio  = 39.0 / 33.0
	CrateWeightFactor = 2.6
	SampledDivisor    = 5
	RestockRate       = 2
	ShelfReachGain    = 1.5
)

// A name carrying the word without a value cannot be checked here, and must
// not be reported.
type Reading struct {
	Share float64
}
