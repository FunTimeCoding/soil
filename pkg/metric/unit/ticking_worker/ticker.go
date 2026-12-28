package ticking_worker

import "github.com/funtimecoding/soil/pkg/face"

func (w *Worker) Ticker() face.Ticker {
	return w.ticker
}
