package mock_client

import "context"

func (c *Client) AddToRepository(
	_ context.Context,
	_ string,
	_ string,
	_ bool,
) error {
	return c.fail
}
