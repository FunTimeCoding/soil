package mock_client

import "context"

func (c *Client) Create(
	x context.Context,
	_ string,
	_ string,
	_ string,
	_ string,
	_ string,
) error {
	return c.failure
}
