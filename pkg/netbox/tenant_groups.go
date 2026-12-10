package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tenant_group"
)

func (c *Client) TenantGroups(x context.Context) ([]*tenant_group.Group, error) {
	result, _, e := c.client.TenancyAPI.TenancyTenantGroupsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return tenant_group.NewSlice(result.Results), nil
}
