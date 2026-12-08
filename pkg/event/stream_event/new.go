package stream_event

func New(
	name string,
	text string,
) *Event {
	return &Event{Name: name, Text: text}
}
