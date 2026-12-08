package notifier

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (n *Notifier) send(e *stream_event.Event) {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	for c := range n.subscribers {
		select {
		case c <- e:
		default:
		}
	}
}
