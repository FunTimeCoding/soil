package raid_log_watcher

import "github.com/funtimecoding/soil/pkg/errors/classify"

func (w *Watcher) report(failures []error) {
	for _, e := range failures {
		if classify.Reportable(e) {
			w.reporter.CaptureException(e)

			continue
		}

		w.logger.Structured("watch deferred", "error", e.Error())
	}
}
