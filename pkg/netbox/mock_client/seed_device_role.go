package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) SeedDeviceRole(name string) {
	v := netbox.NewDeviceRoleWithDefaults()
	v.SetId(c.nextIdentifier())
	v.SetName(name)
	c.roles = append(c.roles, device_role.New(v))
}
