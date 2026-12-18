package mock_client

import "context"

func (c *Client) DeleteRun(
	_ context.Context,
	_ string,
	_ string,
	_ int64,
) error {
	return c.Failure
}
