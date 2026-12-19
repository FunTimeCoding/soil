package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
)

func (c *Client) DeviceRole(
	_ context.Context,
	n string,
) (*device_role.Role, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.roles,
		n,
		func(v *device_role.Role) string { return v.Name },
		constant.DeviceRoleKind,
	)
}
