package raid_log_watcher

import "context"

func (w *Watcher) Start(x context.Context) {
	y := w.scope.Open(x)
	w.running.Go(
		func() {
			w.recovery.RunContext(y, func() { w.run(y) })
		},
	)
}
