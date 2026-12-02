package dangling

func New(
	state string,
	target string,
) *Dangling {
	return &Dangling{State: state, Target: target}
}
