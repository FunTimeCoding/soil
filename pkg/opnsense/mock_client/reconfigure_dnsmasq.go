package mock_client

import "context"

func (c *Client) ReconfigureDnsmasq(context.Context) error {
	c.record("ReconfigureDnsmasq")

	return c.Failure
}
