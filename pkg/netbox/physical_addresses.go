package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
)

func (c *Client) PhysicalAddresses(x context.Context) ([]*physical_address.Address, error) {
	if len(c.cache.PhysicalAddresses) > 0 {
		return c.cache.PhysicalAddresses, nil
	}

	var result []netbox.MACAddress
	var offset int32

	for {
		page, e := c.physicalAddressesOffset(x, offset)

		if e != nil {
			return nil, e
		}

		result = append(result, page...)

		if len(page) < int(constant.PageLimit) {
			break
		}

		offset += constant.PageLimit
	}

	if len(result) == 0 {
		return nil, not_found.Format("no physical addresses found")
	}

	c.cache.PhysicalAddresses = physical_address.NewSlice(result)

	return c.cache.PhysicalAddresses, nil
}
