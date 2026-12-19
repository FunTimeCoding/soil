package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
)

func (c *Client) PhysicalAddresses(x context.Context) ([]*physical_address.Address, error) {
	if len(c.cache.PhysicalAddresses) > 0 {
		return c.cache.PhysicalAddresses, nil
	}

	result, e := everyPage(
		func(limit int32, offset int32) ([]netbox.MACAddress, bool, error) {
			return c.physicalAddressesPage(x, limit, offset)
		},
	)

	if e != nil {
		return nil, e
	}

	if len(result) == 0 {
		return nil, not_found.Format("no physical addresses found")
	}

	c.cache.PhysicalAddresses = physical_address.NewSlice(result)

	return c.cache.PhysicalAddresses, nil
}
