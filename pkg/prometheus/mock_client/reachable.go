package mock_client

import "context"

func (c *Client) Reachable(x context.Context) error {
	return c.Failure
}
