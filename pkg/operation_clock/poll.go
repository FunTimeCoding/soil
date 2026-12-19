package operation_clock

import "github.com/funtimecoding/soil/pkg/errors/classify"

func (c *Clock) Poll() {
	failures := c.tick(c.context)

	if c.context.Err() != nil {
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
