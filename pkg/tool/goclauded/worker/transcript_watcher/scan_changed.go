package transcript_watcher

import "context"

func (w *Watcher) scanChanged(x context.Context) {
	for identifier, sourcePath := range w.changed {
		w.sync(x, identifier, sourcePath)
	}

	w.changed = make(map[string]string)
}
