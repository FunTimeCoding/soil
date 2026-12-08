package mock_notifier

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (n *Notifier) send(e *stream_event.Event) {
	for c := range n.subscribers {
		select {
		case c <- e:
		default:
		}
	}
}
