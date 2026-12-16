package probe_outcome

func New(
	host string,
	result string,
) *Outcome {
	return &Outcome{Host: host, Result: result}
}
