package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network"
)

func (c *Client) WirelessNetworks(x context.Context) ([]*wireless_network.Network, error) {
	result, _, e := c.client.WirelessAPI.WirelessWirelessLansList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return wireless_network.NewSlice(result.Results), nil
}
