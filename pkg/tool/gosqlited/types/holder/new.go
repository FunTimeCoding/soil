package holder

func New(
	process int,
	command string,
) *Holder {
	return &Holder{Process: process, Command: command}
}
