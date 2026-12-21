package transcript_watcher

import (
	"context"
	"github.com/fsnotify/fsnotify"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (w *Watcher) Start(x context.Context) {
	w.started.Do(
		func() {
			n, e := fsnotify.NewWatcher()
			errors.Panic(e)
			w.notifier = n
			w.addDirectories()
			go w.run(w.scope.Open(x))
		},
	)
}
