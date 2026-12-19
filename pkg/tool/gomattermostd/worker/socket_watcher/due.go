package socket_watcher

import (
	"github.com/funtimecoding/soil/pkg/watch/digest/event"
	"time"
)

func (w *Watcher) Due(
	now time.Time,
	window time.Duration,
) map[string][]*event.Event {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	result := map[string][]*event.Event{}

	for root, at := range w.opened {
		if now.Sub(at) < window {
			continue
		}

		result[root] = w.buffer[root]
		delete(w.buffer, root)
		delete(w.opened, root)
	}

	return result
}
