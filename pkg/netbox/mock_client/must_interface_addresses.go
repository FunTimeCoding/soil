package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
)

func (c *Client) MustInterfaceAddresses(
	x context.Context,
	interfaceIdentifier int64,
) internet_address_list.List {
	result, e := c.InterfaceAddresses(x, interfaceIdentifier)
	errors.PanicOnError(e)

	return result
}
