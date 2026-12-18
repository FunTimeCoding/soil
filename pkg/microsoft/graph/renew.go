package graph

import "context"

func (c *Client) Renew(x context.Context) error {
	_, e := c.current(x, true)

	return e
}
