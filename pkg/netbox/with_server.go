package netbox

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func WithServer(locator string) Option {
	return func(c *Client) {
		c.client.GetConfig().Servers = netbox.ServerConfigurations{
			{URL: locator},
		}
	}
}
