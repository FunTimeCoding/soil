package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"net"
)

func (c *Client) HardwarePhysicalAddresses(
	x context.Context,
	a net.HardwareAddr,
) ([]*physical_address.Address, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.MACAddress, bool, error) {
			result, _, f := c.client.DcimAPI.DcimMacAddressesList(x).MacAddress(
				[]string{a.String()},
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

	return physical_address.NewSlice(rows), nil
}
