package mock

type Worker struct {
	Started int
}

func (w *Worker) Start() {
	w.Started++
}

func (w *Worker) Close() {}
