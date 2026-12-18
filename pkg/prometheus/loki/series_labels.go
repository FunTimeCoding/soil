package loki

import (
	"context"
	"time"
)

func (c *Client) SeriesLabels(
	x context.Context,
	match string,
	start time.Time,
	end time.Time,
) ([]map[string]string, error) {
	return c.basic.SeriesLabels(x, match, start, end)
}
