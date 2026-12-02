package owned_report

func New(
	states []string,
	files []string,
	unknown []string,
) *Report {
	return &Report{States: states, Files: files, Unknown: unknown}
}
