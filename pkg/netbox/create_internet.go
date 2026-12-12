package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"net"
)

func (c *Client) CreateInternet(
	x context.Context,
	objectType string,
	objectIdentifier int64,
	i net.IP,
	m net.IPMask,
) (*netbox.IPAddress, error) {
	address := AddressMask(i, m)
	console.Format("Address: %s\n", address)
	q := netbox.NewWritableIPAddressRequest(address)
	q.SetAssignedObjectType(objectType)
	q.SetAssignedObjectId(objectIdentifier)
	result, _, e := c.client.IpamAPI.IpamIpAddressesCreate(x).WritableIPAddressRequest(
		*q,
	).Execute()
	console.Format("Create address result: %+v\n", result)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return result, nil
}
