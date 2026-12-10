package counting_source

import "context"

func (c *Client) ReconfigureDnsmasq(x context.Context) error {
	c.reconfigured++

	return c.OpnsenseClient.ReconfigureDnsmasq(x)
}
