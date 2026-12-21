package transcript_watcher

import "github.com/funtimecoding/soil/pkg/errors"

func (w *Watcher) addDirectories() {
	for _, d := range w.directories() {
		errors.Panic(w.notifier.Add(d))
	}
}
