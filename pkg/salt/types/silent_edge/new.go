package silent_edge

func New(
	state string,
	kind string,
	target string,
	line int,
	minions int,
) *Edge {
	return &Edge{
		State:   state,
		Kind:    kind,
		Target:  target,
		Line:    line,
		Minions: minions,
	}
}
