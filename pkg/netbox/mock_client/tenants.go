package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func (c *Client) Tenants(context.Context) ([]*tenant.Tenant, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
