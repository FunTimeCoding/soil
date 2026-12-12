package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"net"
)

func (c *Client) CreatePhysicalInterface(
	x context.Context,
	a net.HardwareAddr,
	description string,
	i *network.Interface,
) (*physical_address.Address, error) {
	q := netbox.NewMACAddressRequest(a.String())

	if description != "" {
		q.SetDescription(description)
	}

	q.SetAssignedObjectType(constant.InterfaceAddress)
	q.SetAssignedObjectId(i.Identifier)
	result, _, e := c.client.DcimAPI.DcimMacAddressesCreate(x).MACAddressRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return physical_address.New(result), nil
}
