package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) SeedTenant(name string) {
	v := netbox.NewTenantWithDefaults()
	v.SetId(c.nextIdentifier())
	v.SetName(name)
	c.tenants = append(c.tenants, tenant.New(v))
}
