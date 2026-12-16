package worker

func (w *Worker) WakeOn(c <-chan struct{}) *Worker {
	w.wakeOn = c

	return w
}
