package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_network_group"
)

func (c *Client) VirtualNetworkGroups(x context.Context) ([]*virtual_network_group.Group, error) {
	result, _, e := c.client.IpamAPI.IpamVlanGroupsList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return virtual_network_group.NewSlice(result.Results), nil
}
