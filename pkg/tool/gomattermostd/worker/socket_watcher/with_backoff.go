package socket_watcher

import "time"

func (w *Watcher) WithBackoff(
	minimum time.Duration,
	maximum time.Duration,
) *Watcher {
	w.supervisor.WithBackoff(minimum, maximum)

	return w
}
