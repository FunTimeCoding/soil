package mock_client

import "context"

func (c *Client) DeleteList(context.Context, int) error {
	return c.Failure
}
