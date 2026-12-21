package transcript_watcher

import "github.com/funtimecoding/soil/pkg/errors"

func (w *Watcher) Close() {
	w.scope.Cancel()
	w.started.Do(func() { close(w.done) })
	<-w.done

	if w.notifier != nil {
		errors.LogClose(w.notifier)
	}
}
