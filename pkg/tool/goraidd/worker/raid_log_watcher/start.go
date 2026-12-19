package raid_log_watcher

func (w *Watcher) Start() {
	w.running.Go(
		func() {
			w.recovery.Run(w.run)
		},
	)
}
