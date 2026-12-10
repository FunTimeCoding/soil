package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) Tenant(
	x context.Context,
	n string,
) (*tenant.Tenant, error) {
	result, e := c.Tenants(x)

	if e != nil {
		return nil, e
	}

	for _, t := range result {
		if t.Name == n {
			return t, nil
		}
	}

	return nil, not_found.New(constant.TenantKind, n)
}
