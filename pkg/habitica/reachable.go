package habitica

import "context"

func (c *Client) Reachable(x context.Context) error {
	_, e := c.user(x)

	return e
}
