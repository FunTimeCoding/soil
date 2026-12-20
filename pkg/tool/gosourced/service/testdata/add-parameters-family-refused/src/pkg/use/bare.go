package use

import "example/pkg/worker"

func Bare(w worker.Worker) {
	w.Start()
}
