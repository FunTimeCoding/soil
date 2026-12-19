package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network"
)

func (c *Client) VirtualNetworks(x context.Context) ([]*virtual_network.Network, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.VLAN, bool, error) {
			result, _, f := c.client.IpamAPI.IpamVlansList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return virtual_network.NewSlice(rows), nil
}
