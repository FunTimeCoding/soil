package error_report

func New(
	service string,
	version string,
) *Report {
	return &Report{
		Service:  service,
		Version:  version,
		Contexts: map[string]map[string]any{},
	}
}
