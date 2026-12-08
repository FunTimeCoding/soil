package worker

func (w *Worker) Start() {
	w.running.Go(
		func() {
			w.recovery.Run(w.run)
		},
	)
}
