package use

import (
	"context"
	"other.test/lib/clock"
	"other.test/lib/worker"
)

func Tick(
	x context.Context,
	c *clock.Clock,
	w worker.Worker,
) {
	c.Start()
	w.Start()
}
