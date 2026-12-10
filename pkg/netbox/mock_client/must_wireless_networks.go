package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network"
)

func (c *Client) MustWirelessNetworks(x context.Context) []*wireless_network.Network {
	result, e := c.WirelessNetworks(x)
	errors.PanicOnError(e)

	return result
}
