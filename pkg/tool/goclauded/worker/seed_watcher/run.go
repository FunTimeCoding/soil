package seed_watcher

import (
	"context"
	"github.com/fsnotify/fsnotify"
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (w *Watcher) run(y context.Context) {
	w.recovery.RunContext(y, func() { w.scan(y) })
	n, e := fsnotify.NewWatcher()
	errors.Panic(e)
	defer func() { errors.Panic(n.Close()) }()
	w.addDirectories(n)
	sweep := time.NewTicker(10 * time.Minute)
	defer sweep.Stop()
	debounce := time.NewTimer(0)
	<-debounce.C
	var dirty bool

	for {
		select {
		case <-y.Done():
			return
		case <-sweep.C:
			w.recovery.RunContext(
				y,
				func() {
					w.addDirectories(n)
					w.scan(y)
				},
			)
		case v, okay := <-n.Events:
			if !okay {
				return
			}

			if !v.Has(fsnotify.Create) && !v.Has(fsnotify.Write) &&
				!v.Has(fsnotify.Remove) && !v.Has(fsnotify.Rename) {
				continue
			}

			dirty = true
			debounce.Reset(1 * time.Second)
		case <-debounce.C:
			if dirty {
				w.recovery.RunContext(
					y,
					func() {
						w.addDirectories(n)
						w.scan(y)
					},
				)
				dirty = false
			}
		case f, okay := <-n.Errors:
			if !okay {
				return
			}

			w.reporter.CaptureException(f)
		}
	}
}
