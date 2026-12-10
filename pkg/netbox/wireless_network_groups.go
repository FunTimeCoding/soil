package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network_group"
)

func (c *Client) WirelessNetworkGroups(x context.Context) ([]*wireless_network_group.Group, error) {
	result, _, e := c.client.WirelessAPI.WirelessWirelessLanGroupsList(
		x,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return wireless_network_group.NewSlice(result.Results), nil
}
