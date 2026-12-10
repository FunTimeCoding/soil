package message_worker

func (w *Worker) Close() {
	w.close.Do(
		func() {
			close(w.stop)
			w.cancel()
			w.start.Do(func() { close(w.done) })
			<-w.done
		},
	)
}
