package worker

func (w *Watcher) Start() {
	w.running.Go(
		func() {
			w.recovery.Run(w.run)
		},
	)
}
