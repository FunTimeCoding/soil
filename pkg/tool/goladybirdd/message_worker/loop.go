package message_worker

func (w *Worker) loop() {
	defer close(w.done)

	for {
		select {
		case <-w.stop:
			return
		case r := <-w.queue:
			w.recovery.Run(func() { w.settle(w.handle(w.context, r)) })
		}
	}
}
