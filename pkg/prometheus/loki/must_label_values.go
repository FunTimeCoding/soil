package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (c *Client) MustLabelValues(
	x context.Context,
	start time.Time,
	end time.Time,
	label string,
) []string {
	result, e := c.LabelValues(x, start, end, label)
	errors.PanicOnError(e)

	return result
}
