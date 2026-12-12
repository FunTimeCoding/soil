package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) RenameDeviceRole(
	x context.Context,
	name string,
	newName string,
) (*device_role.Role, error) {
	r, e := c.DeviceRole(x, name)

	if e != nil {
		return nil, e
	}

	q := netbox.NewPatchedWritableDeviceRoleRequest()
	q.SetName(newName)
	q.SetSlug(slug(newName))
	result, _, f := c.client.DcimAPI.DcimDeviceRolesPartialUpdate(
		x,
		r.Identifier,
	).PatchedWritableDeviceRoleRequest(*q).Execute()

	if f != nil {
		return nil, refusal.Classify(f)
	}

	c.cache.DeviceRoles = nil

	return device_role.New(result), nil
}
