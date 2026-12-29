package concern_report

func (r *Report) Uncheck(
	kind string,
	reason string,
) {
	r.Unchecked[kind] = reason
}
