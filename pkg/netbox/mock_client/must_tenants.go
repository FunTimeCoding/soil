package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) MustTenants(x context.Context) []*tenant.Tenant {
	result, e := c.Tenants(x)
	errors.PanicOnError(e)

	return result
}
