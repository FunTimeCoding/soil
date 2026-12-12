package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"net"
)

func (c *Client) CreatePhysical(
	x context.Context,
	a net.HardwareAddr,
	description string,
) (*physical_address.Address, error) {
	q := netbox.NewMACAddressRequest(a.String())

	if description != "" {
		q.SetDescription(description)
	}

	result, _, e := c.client.DcimAPI.DcimMacAddressesCreate(x).MACAddressRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.PhysicalAddresses = nil

	return physical_address.New(result), nil
}
