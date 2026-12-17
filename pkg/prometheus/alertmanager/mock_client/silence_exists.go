package mock_client

import "context"

func (c *Client) SilenceExists(x context.Context, _ string) (bool, error) {
	return false, c.failure
}
