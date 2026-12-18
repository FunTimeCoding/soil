package loki

import "context"

func (c *Client) Statistic(x context.Context, query string) (string, error) {
	return c.basic.Statistic(x, query)
}
