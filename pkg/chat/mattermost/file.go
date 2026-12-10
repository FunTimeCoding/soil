package mattermost

import "context"

func (c *Client) File(
	x context.Context,
	identifier string,
) ([]byte, error) {
	result, r, e := c.client.GetFile(x, identifier)

	return result, wrapError(r, e)
}
