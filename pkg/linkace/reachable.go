package linkace

import "context"

func (c *Client) Reachable(x context.Context) error {
	_, e := c.ListsPage(x, 1)

	return e
}
