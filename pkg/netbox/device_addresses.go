package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceAddresses(
	x context.Context,
	device string,
) ([]*internet_address.Address, error) {
	result, _, e := c.client.IpamAPI.IpamIpAddressesList(x).Device(
		[]string{device},
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return internet_address.NewSlice(result.Results), nil
}
