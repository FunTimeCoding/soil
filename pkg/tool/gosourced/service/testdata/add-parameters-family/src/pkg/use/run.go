package use

import (
	"context"
	"example/pkg/worker"
)

func Run(
	x context.Context,
	w worker.Worker,
) {
	w.Start()
}
