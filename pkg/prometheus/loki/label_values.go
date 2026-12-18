package loki

import (
	"context"
	"time"
)

func (c *Client) LabelValues(
	x context.Context,
	start time.Time,
	end time.Time,
	label string,
) ([]string, error) {
	return c.basic.LabelValues(x, start, end, label)
}
