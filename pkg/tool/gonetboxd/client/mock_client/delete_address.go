package mock_client

import "context"

func (c *Client) DeleteAddress(
	_ context.Context,
	_ int64,
) error {
	return c.Failure
}
