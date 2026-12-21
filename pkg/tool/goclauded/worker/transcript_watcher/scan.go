package transcript_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
)

func (w *Watcher) scan(y context.Context) {
	for _, e := range w.rescan(y) {
		if classify.Reportable(e) {
			w.reporter.CaptureException(e)
		}
	}
}
