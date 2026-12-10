package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
)

func (c *Client) PowerOutlets(context.Context) ([]*power_outlet.Outlet, error) {
	return nil, c.Failure
}
