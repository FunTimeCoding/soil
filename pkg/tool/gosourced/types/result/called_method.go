package result

type CalledMethod struct {
	Name    string
	Total   int
	Callers []*Caller
}
