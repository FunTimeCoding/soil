package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"time"
)

func (c *Clock) Poll(x context.Context) {
	started := time.Now()
	failures := c.tick(x)

	if observe := c.observe.Load(); observe != nil {
		(*observe)(time.Since(started))
	}

	if x.Err() != nil {
		return
	}

	for _, e := range failures {
		if classify.Reportable(e) {
			c.reporter.CaptureException(e)

			continue
		}

		c.logger.Structured("tick deferred", "error", e.Error())
	}
}
