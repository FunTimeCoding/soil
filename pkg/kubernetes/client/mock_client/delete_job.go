package mock_client

import "context"

func (c *Client) DeleteJob(
	_ context.Context,
	_ string,
	_ string,
) error {
	return c.Failure
}
