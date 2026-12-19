package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) Tenant(
	_ context.Context,
	n string,
) (*tenant.Tenant, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.tenants,
		n,
		func(v *tenant.Tenant) string { return v.Name },
		constant.TenantKind,
	)
}
