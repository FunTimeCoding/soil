package mock_notifier

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func New() *Notifier {
	return &Notifier{subscribers: make(map[chan *stream_event.Event]struct{})}
}
