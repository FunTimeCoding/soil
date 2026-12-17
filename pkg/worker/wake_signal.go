package worker

func (w *Worker) WakeSignal(c <-chan struct{}) *Worker {
	w.wakeSignal = c

	return w
}
