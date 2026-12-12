package loki

import "context"

func (c *Client) Reachable(x context.Context) error {
	return c.basic.Reachable(x)
}
