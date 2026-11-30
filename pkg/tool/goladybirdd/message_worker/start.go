package message_worker

func (w *Worker) Start() {
	w.start.Do(func() { go w.loop() })
}
