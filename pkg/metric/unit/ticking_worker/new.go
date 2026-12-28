package ticking_worker

import "github.com/funtimecoding/soil/pkg/face"

func New(t face.Ticker) *Worker {
	return &Worker{ticker: t}
}
