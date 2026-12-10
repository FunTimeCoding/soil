package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network"
)

func (c *Client) VirtualNetworks(x context.Context) ([]*virtual_network.Network, error) {
	result, _, e := c.client.IpamAPI.IpamVlansList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return virtual_network.NewSlice(result.Results), nil
}
