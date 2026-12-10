package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) MustInterfaceAddresses(
	x context.Context,
	interfaceIdentifier int32,
) []*internet_address.Address {
	result, e := c.InterfaceAddresses(x, interfaceIdentifier)
	errors.PanicOnError(e)

	return result
}
