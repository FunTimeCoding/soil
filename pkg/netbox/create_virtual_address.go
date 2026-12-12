package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateVirtualAddress(
	x context.Context,
	interfaceIdentifier int64,
	address string,
	status string,
	domainName string,
) (*internet_address.Address, error) {
	q := netbox.NewWritableIPAddressRequest(address)
	q.SetAssignedObjectType(constant.VirtualInterfaceAddress)
	q.SetAssignedObjectId(interfaceIdentifier)

	if status != "" {
		q.SetStatus(netbox.PatchedWritableIPAddressRequestStatus(status))
	}

	if domainName != "" {
		q.SetDnsName(domainName)
	}

	result, _, e := c.client.IpamAPI.IpamIpAddressesCreate(x).WritableIPAddressRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return internet_address.New(result), nil
}
