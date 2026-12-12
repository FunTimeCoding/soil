package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/address_change"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) UpdateAddress(
	_ context.Context,
	identifier int64,
	d *address_change.Change,
) (*internet_address.Address, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.addressByIdentifier(identifier)

	if result == nil {
		return nil, not_found.New(constant.InternetAddressKind, identifier)
	}

	if d.DomainName != nil {
		result.DomainName = *d.DomainName
	}

	if d.Status != nil {
		result.Status = *d.Status
	}

	if d.Description != nil {
		result.Description = *d.Description
	}

	c.record("UpdateAddress", result.Name)

	return result, nil
}
