package dangling_requisite

func New(
	state string,
	owner string,
	module string,
	target string,
	line int,
) *Requisite {
	return &Requisite{
		State:  state,
		Owner:  owner,
		Module: module,
		Target: target,
		Line:   line,
	}
}
