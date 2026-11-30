package option

type Issue struct {
	Notation     bool
	All          bool
	Verbose      bool
	Copyable     bool
	Organization string
	Projects     []string
}
