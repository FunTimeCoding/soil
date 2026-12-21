package raid_log_watcher

import (
	"context"
	"github.com/fsnotify/fsnotify"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (w *Watcher) run(y context.Context) {
	for _, p := range w.prepare {
		if y.Err() != nil {
			return
		}

		w.recovery.RunContext(y, func() { w.report(p(y)) })
	}

	v, e := fsnotify.NewWatcher()
	errors.Panic(e)
	defer func() { errors.Panic(v.Close()) }()

	if y.Err() != nil {
		return
	}

	for _, p := range w.paths {
		errors.Panic(v.Add(p))
	}

	w.logger.Structured("watcher_start", "paths", w.paths)

	for {
		select {
		case <-y.Done():
			return
		case event, okay := <-v.Events:
			if !okay {
				return
			}

			w.recovery.RunContext(y, func() { w.report(w.handle(y, event)) })
		case f, okay := <-v.Errors:
			if !okay {
				return
			}

			panic(f)
		}
	}
}
