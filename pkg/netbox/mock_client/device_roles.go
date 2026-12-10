package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
)

func (c *Client) DeviceRoles(context.Context) ([]*device_role.Role, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.roles, nil
}
