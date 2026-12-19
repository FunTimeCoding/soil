package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
)

func (c *Client) InternetAddresses(x context.Context) (internet_address_list.List, error) {
	if len(c.cache.InternetAddresses) > 0 {
		return c.cache.InternetAddresses, nil
	}

	result, e := everyPage(
		func(limit int32, offset int32) ([]netbox.IPAddress, bool, error) {
			return c.internetAddressesPage(x, limit, offset)
		},
	)

	if e != nil {
		return nil, e
	}

	if len(result) == 0 {
		return nil, not_found.Format("no internet addresses found")
	}

	c.cache.InternetAddresses = internet_address.NewSlice(result)

	return c.cache.InternetAddresses, nil
}
