package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) CreateTenant(
	x context.Context,
	name string,
) (*tenant.Tenant, error) {
	q := netbox.NewTenantRequest(name, slug(name))
	result, _, e := c.client.TenancyAPI.TenancyTenantsCreate(x).TenantRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.Tenants = nil

	return tenant.New(result), nil
}
