package loki

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (c *Client) MustLabels(
	x context.Context,
	start time.Time,
	end time.Time,
) []string {
	result, e := c.Labels(x, start, end)
	errors.PanicOnError(e)

	return result
}
