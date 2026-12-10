package mock_client

import "context"

func (c *Client) Wake(
	_ context.Context,
	_ string,
) error {
	return c.Failure
}
