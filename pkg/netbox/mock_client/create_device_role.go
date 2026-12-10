package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
)

func (c *Client) CreateDeviceRole(
	_ context.Context,
	_ string,
	_ bool,
) (*device_role.Role, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
