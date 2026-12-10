package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_chassis"
)

func (c *Client) VirtualChassis(context.Context) ([]*virtual_chassis.Chassis, error) {
	return nil, c.Failure
}
