package mock_client

import "context"

func (c *Client) DeleteHost(
	_ context.Context,
	_ string,
) error {
	return c.Failure
}
