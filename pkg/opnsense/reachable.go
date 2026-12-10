package opnsense

import "context"

func (c *Client) Reachable(x context.Context) error {
	_, e := c.Interfaces(x)

	return e
}
