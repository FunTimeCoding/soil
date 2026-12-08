package notifier

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func (n *Notifier) NotifyImmediate(e *stream_event.Event) {
	n.send(e)
}
