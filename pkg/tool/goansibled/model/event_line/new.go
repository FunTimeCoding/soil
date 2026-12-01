package event_line

func New(
	run uint,
	sequence int,
	content string,
) *Line {
	return &Line{RunIdentifier: run, Sequence: sequence, Content: content}
}
