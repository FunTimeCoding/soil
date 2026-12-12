package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/address_change"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) UpdateAddress(
	x context.Context,
	identifier int64,
	d *address_change.Change,
) (*internet_address.Address, error) {
	w := netbox.NewPatchedWritableIPAddressRequest()

	if d.DomainName != nil {
		w.SetDnsName(*d.DomainName)
	}

	if d.Status != nil {
		s, e := netbox.NewPatchedWritableIPAddressRequestStatusFromValue(
			*d.Status,
		)

		if e != nil {
			return nil, validation.New(constant.AddressStatusUnknown, *d.Status)
		}

		w.SetStatus(*s)
	}

	if d.Description != nil {
		w.SetDescription(*d.Description)
	}

	result, _, e := c.client.IpamAPI.
		IpamIpAddressesPartialUpdate(x, identifier).
		PatchedWritableIPAddressRequest(*w).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return internet_address.New(result), nil
}
