package constant

type Truth int

const (
	TruthFalse Truth = iota
	TruthTrue
	TruthUnknown
	TruthFailed
)
