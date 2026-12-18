package loki

import (
	"context"
	"time"
)

func (c *Client) Labels(
	x context.Context,
	start time.Time,
	end time.Time,
) ([]string, error) {
	return c.basic.Labels(x, start, end)
}
