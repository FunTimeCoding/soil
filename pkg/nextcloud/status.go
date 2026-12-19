package nextcloud

import "context"

func (c *Client) Status(x context.Context) error {
	return c.basic.Propfind(x)
}
