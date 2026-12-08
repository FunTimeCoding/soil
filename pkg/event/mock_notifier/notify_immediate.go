package mock_notifier

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (n *Notifier) NotifyImmediate(e *stream_event.Event) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	n.Immediate = append(n.Immediate, e)
	n.send(e)
}
