package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
)

func (c *Client) MustPhysicalAddresses(x context.Context) []*physical_address.Address {
	result, e := c.PhysicalAddresses(x)
	errors.PanicOnError(e)

	return result
}
