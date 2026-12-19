package mock_client

import "context"

func (c *Client) JobRunning(
	_ context.Context,
	_ string,
	_ string,
) (bool, error) {
	return false, c.Failure
}
