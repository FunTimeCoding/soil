package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tenant_group"
)

func (c *Client) TenantGroups(x context.Context) ([]*tenant_group.Group, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.TenantGroup, bool, error) {
			result, _, f := c.client.TenancyAPI.TenancyTenantGroupsList(x).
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

	return tenant_group.NewSlice(rows), nil
}
