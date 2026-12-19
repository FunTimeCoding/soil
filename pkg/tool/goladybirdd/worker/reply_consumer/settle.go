package reply_consumer

import "github.com/funtimecoding/soil/pkg/errors/classify"

func (c *Consumer) settle(e error) {
	if e == nil {
		return
	}

	if classify.Reportable(e) {
		c.reporter.CaptureException(e)

		return
	}

	c.logger.Plain("message refused: %v", e)
}
