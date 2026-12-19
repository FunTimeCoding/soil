package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
)

func (c *Client) PrefixAddresses(
	x context.Context,
	prefix string,
) (internet_address_list.List, error) {
	result, e := everyPage(
		func(limit int32, offset int32) ([]netbox.IPAddress, bool, error) {
			return c.prefixAddressesPage(x, prefix, limit, offset)
		},
	)

	if e != nil {
		return nil, e
	}

	return internet_address.NewSlice(result), nil
}
