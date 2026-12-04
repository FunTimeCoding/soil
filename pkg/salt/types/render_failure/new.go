package render_failure

func New(
	state string,
	minions []string,
) *Failure {
	return &Failure{State: state, Minions: minions}
}
