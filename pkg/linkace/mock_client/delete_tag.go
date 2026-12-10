package mock_client

import "context"

func (c *Client) DeleteTag(context.Context, int) error {
	return c.Failure
}
