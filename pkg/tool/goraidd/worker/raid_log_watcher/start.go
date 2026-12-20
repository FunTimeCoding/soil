package raid_log_watcher

import "context"

func (w *Watcher) Start(x context.Context) {
	w.running.Go(
		func() {
			w.recovery.Run(w.run)
		},
	)
}
