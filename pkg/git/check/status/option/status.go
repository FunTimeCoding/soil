package option

type Status struct {
	Notation bool
	All      bool
	Verbose  bool
	Path     string
	Depth    int
	Exclude  []string
}
