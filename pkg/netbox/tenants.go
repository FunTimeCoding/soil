package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) Tenants(x context.Context) ([]*tenant.Tenant, error) {
	if len(c.cache.Tenants) != 0 {
		return c.cache.Tenants, nil
	}

	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Tenant, bool, error) {
			result, _, f := c.client.TenancyAPI.TenancyTenantsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	c.cache.Tenants = tenant.NewSlice(rows)

	return c.cache.Tenants, nil
}
