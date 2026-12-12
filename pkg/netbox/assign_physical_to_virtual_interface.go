package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) AssignPhysicalToVirtualInterface(
	x context.Context,
	p *physical_address.Address,
	identifier int64,
) (*physical_address.Address, error) {
	q := netbox.NewMACAddressRequest(p.Name)
	q.SetAssignedObjectType(constant.VirtualInterfaceAddress)
	q.SetAssignedObjectId(identifier)
	result, _, e := c.client.DcimAPI.DcimMacAddressesUpdate(
		x,
		p.Identifier,
	).MACAddressRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.PhysicalAddresses = nil

	return physical_address.New(result), nil
}
