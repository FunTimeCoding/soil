package socket_watcher

import "context"

func (w *Watcher) Start(x context.Context) {
	w.mutex.Lock()

	if w.running {
		w.mutex.Unlock()

		return
	}

	w.running = true
	w.mutex.Unlock()
	w.selfIdentifier()
	subscriptions, e := w.store.All()

	if e != nil {
		w.reporter.CaptureException(e)
	}

	for _, v := range subscriptions {
		w.Index(context.Background(), v.RootIdentifier)
	}

	w.supervisor.Start(x)
	w.logger.Structured("watcher_start", "subscriptions", len(subscriptions))
}
