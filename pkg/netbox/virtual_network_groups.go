package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network_group"
)

func (c *Client) VirtualNetworkGroups(x context.Context) ([]*virtual_network_group.Group, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.VLANGroup, bool, error) {
			result, _, f := c.client.IpamAPI.IpamVlanGroupsList(x).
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

	return virtual_network_group.NewSlice(rows), nil
}
