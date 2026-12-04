package constant

const (
	MatchKey         = "match"
	MatchGlob        = "glob"
	MatchPcre        = "pcre"
	MatchList        = "list"
	MatchGrain       = "grain"
	MatchGrainPcre   = "grain_pcre"
	MatchCompound    = "compound"
	GrainDelimiter   = ":"
	ListSeparator    = ","
	CompoundAnd      = "and"
	CompoundOr       = "or"
	CompoundNot      = "not"
	CompoundOpen     = "("
	CompoundClose    = ")"
	CompoundMarker   = "@"
	CompoundEngines  = "GPIJLNSER"
	DelimitedEngines = "GPIJ"
	LookaheadOpen    = "(?!"
)

var CompoundMatchers = map[string]string{
	"G": MatchGrain,
	"P": MatchGrainPcre,
	"L": MatchList,
	"E": MatchPcre,
}
