package confluence

import "context"

func (c *Client) Reachable(x context.Context) error {
	_, e := c.User(x)

	return e
}
