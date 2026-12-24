package status

func New(
	name string,
	command string,
	running bool,
	startTime string,
) *Status {
	return &Status{
		Name:      name,
		Command:   command,
		Running:   running,
		StartTime: startTime,
	}
}
