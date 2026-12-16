package worker

func (w *Worker) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}
