package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceRole(
	x context.Context,
	n string,
) (*device_role.Role, error) {
	listed, _, e := c.client.DcimAPI.DcimDeviceRolesList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		device_role.NewSlice(listed.Results),
		n,
		func(v *device_role.Role) string { return v.Name },
		constant.DeviceRoleKind,
	)
}
