package inner

//goanalyze:value-type measured - heap allocated on every step
type Marked struct {
	Value int
}

//goanalyze:value-type
type BareDirective struct {
	Value int
}

type Unmarked struct {
	Value int
}
