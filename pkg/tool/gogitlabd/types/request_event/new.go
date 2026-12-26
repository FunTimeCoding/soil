package request_event

import "github.com/funtimecoding/soil/pkg/watch/digest/event"

func New(
	e *event.Event,
	callsign string,
) *Event {
	return &Event{Event: e, Callsign: callsign}
}
