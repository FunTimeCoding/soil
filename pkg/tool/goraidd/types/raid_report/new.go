package raid_report

func New(
	file string,
	failure string,
	pending bool,
	available bool,
) *Report {
	return &Report{
		File:      file,
		Failure:   failure,
		Pending:   pending,
		Available: available,
	}
}
