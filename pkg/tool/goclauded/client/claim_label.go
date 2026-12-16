package client

import "context"

func (c *Client) ClaimLabel(
	x context.Context,
	sessionIdentifier string,
	key string,
	value string,
	from string,
) (bool, error) {
	return c.swapLabel(x, sessionIdentifier, key, "", value, from)
}
