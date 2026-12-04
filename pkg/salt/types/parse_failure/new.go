package parse_failure

func New(
	state string,
	message string,
) *Failure {
	return &Failure{State: state, Error: message}
}
