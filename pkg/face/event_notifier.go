package face

import "github.com/funtimecoding/soil/pkg/event/stream_event"

type EventNotifier interface {
	NotifyDebounced()
	NotifyImmediate(e *stream_event.Event)
	Subscribe() chan *stream_event.Event
	Unsubscribe(c chan *stream_event.Event)
}
