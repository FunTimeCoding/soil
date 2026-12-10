package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
)

func (c *Client) DeviceRole(
	x context.Context,
	n string,
) (*device_role.Role, error) {
	result, e := c.DeviceRoles(x)

	if e != nil {
		return nil, e
	}

	for _, r := range result {
		if r.Name == n {
			return r, nil
		}
	}

	return nil, not_found.New(constant.DeviceRoleKind, n)
}
