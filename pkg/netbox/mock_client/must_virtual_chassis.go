package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_chassis"
)

func (c *Client) MustVirtualChassis(x context.Context) []*virtual_chassis.Chassis {
	result, e := c.VirtualChassis(x)
	errors.Panic(e)

	return result
}
