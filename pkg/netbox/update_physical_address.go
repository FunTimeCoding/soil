package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) UpdatePhysicalAddress(
	x context.Context,
	a *physical_address.Address,
	i *network.Interface,
) (*physical_address.Address, error) {
	q := netbox.NewMACAddressRequest(a.Name)
	q.SetAssignedObjectType(constant.InterfaceAddress)
	q.SetAssignedObjectId(i.Identifier)
	result, _, e := c.client.DcimAPI.DcimMacAddressesUpdate(
		x,
		a.Identifier,
	).MACAddressRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return physical_address.New(result), nil
}
