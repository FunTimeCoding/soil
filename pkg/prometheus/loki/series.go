package loki

import "context"

func (c *Client) Series(x context.Context, series string) (string, error) {
	return c.basic.Series(x, series)
}
