package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/wireless_network"
)

func (c *Client) WirelessNetworks(x context.Context) ([]*wireless_network.Network, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.WirelessLAN, bool, error) {
			result, _, f := c.client.WirelessAPI.WirelessWirelessLansList(x).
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

	return wireless_network.NewSlice(rows), nil
}
