package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
)

func (c *Client) DevicePowerOutlets(
	_ context.Context,
	device int64,
) ([]*power_outlet.Outlet, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.outlets[device], nil
}
