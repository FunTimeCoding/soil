package mock_notifier

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (n *Notifier) Unsubscribe(c chan *stream_event.Event) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	delete(n.subscribers, c)
	close(c)
}
