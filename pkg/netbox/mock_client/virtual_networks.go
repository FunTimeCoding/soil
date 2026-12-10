package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network"
)

func (c *Client) VirtualNetworks(context.Context) ([]*virtual_network.Network, error) {
	return nil, c.Failure
}
