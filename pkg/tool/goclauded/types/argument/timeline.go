package argument

type Timeline struct {
	Start  string
	End    string
	Kinds  []string
	Limit  int
	Offset int
	Full   bool
}
