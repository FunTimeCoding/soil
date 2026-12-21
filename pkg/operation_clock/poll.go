package operation_clock

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
)

func (c *Clock) Poll(x context.Context) {
	failures := c.tick(x)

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
