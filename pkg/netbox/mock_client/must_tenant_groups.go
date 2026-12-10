package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/tenant_group"
)

func (c *Client) MustTenantGroups(x context.Context) []*tenant_group.Group {
	result, e := c.TenantGroups(x)
	errors.PanicOnError(e)

	return result
}
