package mock_client

import "context"

func (c *Client) DeletePhysical(
	_ context.Context,
	_ int64,
) error {
	return c.Failure
}
