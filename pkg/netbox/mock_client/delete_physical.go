package mock_client

import "context"

func (c *Client) DeletePhysical(
	_ context.Context,
	_ int32,
) error {
	return c.Failure
}
