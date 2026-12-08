package mock_notifier

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (n *Notifier) Subscribe() chan *stream_event.Event {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	c := make(chan *stream_event.Event, 1)
	n.subscribers[c] = struct{}{}

	return c
}
