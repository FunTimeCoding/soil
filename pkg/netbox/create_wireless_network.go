package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network"
)

func (c *Client) CreateWirelessNetwork(
	x context.Context,
	ssid string,
) (*wireless_network.Network, error) {
	q := netbox.NewWritableWirelessLANRequest(ssid)
	result, _, e := c.client.WirelessAPI.WirelessWirelessLansCreate(x).WritableWirelessLANRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return wireless_network.New(result), nil
}
