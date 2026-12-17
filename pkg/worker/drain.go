package worker

func (w *Worker) drain() {
	select {
	case <-w.wake:
	default:
	}

	select {
	case <-w.wakeSignal:
	default:
	}
}
