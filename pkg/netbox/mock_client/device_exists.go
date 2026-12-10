package mock_client

import "context"

func (c *Client) DeviceExists(
	_ context.Context,
	_ string,
) (bool, error) {
	return false, c.Failure
}
