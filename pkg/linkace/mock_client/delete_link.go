package mock_client

import "context"

func (c *Client) DeleteLink(context.Context, int) error {
	return c.Failure
}
