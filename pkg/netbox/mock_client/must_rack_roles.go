package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/rack_role"
)

func (c *Client) MustRackRoles(x context.Context) []*rack_role.Role {
	result, e := c.RackRoles(x)
	errors.PanicOnError(e)

	return result
}
