package socket_watcher

import (
	"github.com/funtimecoding/soil/pkg/watch/digest/event"
	"time"
)

func (w *Watcher) Record(
	root string,
	e *event.Event,
) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.buffer[root] = append(w.buffer[root], e)

	if _, okay := w.opened[root]; !okay {
		w.opened[root] = time.Now()
	}
}
