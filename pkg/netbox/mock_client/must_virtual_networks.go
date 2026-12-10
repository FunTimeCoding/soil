package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network"
)

func (c *Client) MustVirtualNetworks(x context.Context) []*virtual_network.Network {
	result, e := c.VirtualNetworks(x)
	errors.PanicOnError(e)

	return result
}
