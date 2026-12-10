package proxmox

import "context"

func Get[T any](
	x context.Context,
	c *Client,
	locator string,
	result *T,
) error {
	return c.client.Get(x, locator, result)
}
