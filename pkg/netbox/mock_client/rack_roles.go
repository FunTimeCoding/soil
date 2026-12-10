package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/rack_role"
)

func (c *Client) RackRoles(context.Context) ([]*rack_role.Role, error) {
	return nil, c.Failure
}
