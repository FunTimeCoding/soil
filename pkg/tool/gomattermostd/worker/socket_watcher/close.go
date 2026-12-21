package socket_watcher

import "context"

func (w *Watcher) Close() {
	w.mutex.Lock()

	if !w.running {
		w.mutex.Unlock()

		return
	}

	w.running = false
	parent := w.parent
	w.mutex.Unlock()
	w.supervisor.Close()

	if w.flush != nil {
		w.flush(context.WithoutCancel(parent), w.Drain())
	}
}
