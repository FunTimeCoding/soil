package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateDeviceRole(
	x context.Context,
	name string,
	virtualMachine bool,
) (*device_role.Role, error) {
	q := netbox.NewWritableDeviceRoleRequest(name, slug(name))
	q.SetVmRole(virtualMachine)
	result, _, e := c.client.DcimAPI.DcimDeviceRolesCreate(x).WritableDeviceRoleRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.DeviceRoles = nil

	return device_role.New(result), nil
}
