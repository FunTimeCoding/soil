package client

import "context"

func (c *Client) ReleaseLabel(
	x context.Context,
	sessionIdentifier string,
	key string,
	value string,
	from string,
) (bool, error) {
	return c.swapLabel(x, sessionIdentifier, key, value, "", from)
}
