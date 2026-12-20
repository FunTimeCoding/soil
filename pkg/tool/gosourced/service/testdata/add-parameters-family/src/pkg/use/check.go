package use

import (
	"example/pkg/worker"
	"testing"
)

func Check(
	t *testing.T,
	w worker.Worker,
) {
	w.Start()
}
