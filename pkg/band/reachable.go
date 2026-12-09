package band

import "context"

func (c *Client) Reachable(x context.Context) error {
	_, e := c.GeneralSettings(x)

	return e
}
