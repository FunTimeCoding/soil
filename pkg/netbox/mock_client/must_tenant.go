package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) MustTenant(
	x context.Context,
	n string,
) *tenant.Tenant {
	result, e := c.Tenant(x, n)
	errors.PanicOnError(e)

	return result
}
