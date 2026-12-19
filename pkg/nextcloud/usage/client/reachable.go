package client

import "context"

func (c *Client) Reachable(x context.Context) error {
	_, e := c.Fetch(x)

	return e
}
