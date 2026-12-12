package loki

import "time"

func (c *Client) SeriesLabels(
	match string,
	start time.Time,
	end time.Time,
) ([]map[string]string, error) {
	return c.basic.SeriesLabels(match, start, end)
}
