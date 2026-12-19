package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceAddresses(
	x context.Context,
	device string,
) (internet_address_list.List, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.IPAddress, bool, error) {
			result, _, f := c.client.IpamAPI.IpamIpAddressesList(x).Device(
				[]string{device},
			).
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

	return internet_address.NewSlice(rows), nil
}
