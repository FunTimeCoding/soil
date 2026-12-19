package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) Tenant(
	x context.Context,
	n string,
) (*tenant.Tenant, error) {
	listed, _, e := c.client.TenancyAPI.TenancyTenantsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		tenant.NewSlice(listed.Results),
		n,
		func(v *tenant.Tenant) string { return v.Name },
		constant.TenantKind,
	)
}
