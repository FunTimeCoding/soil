package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tenant_group"
)

func (c *Client) TenantGroups(context.Context) ([]*tenant_group.Group, error) {
	return nil, c.Failure
}
