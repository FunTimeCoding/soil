package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"net"
)

func (c *Client) CreatePhysicalInterface(
	_ context.Context,
	a net.HardwareAddr,
	_ string,
	i *network.Interface,
) (*physical_address.Address, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.record("CreatePhysicalInterface", i.Name, a.String())
	v := netbox.NewMACAddressWithDefaults()
	v.SetId(c.nextIdentifier())
	v.SetDisplay(a.String())
	v.SetMacAddress(a.String())
	v.SetAssignedObjectType(constant.InterfaceAddress)
	v.SetAssignedObjectId(i.Identifier)

	return physical_address.New(v), nil
}
