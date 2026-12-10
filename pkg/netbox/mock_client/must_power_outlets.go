package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
)

func (c *Client) MustPowerOutlets(x context.Context) []*power_outlet.Outlet {
	result, e := c.PowerOutlets(x)
	errors.PanicOnError(e)

	return result
}
