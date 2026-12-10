package mock_client

import "context"

func (c *Client) ReconfigureDnsmasq(context.Context) error {
	return c.Failure
}
