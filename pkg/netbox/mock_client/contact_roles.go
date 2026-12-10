package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/contact_role"
)

func (c *Client) ContactRoles(context.Context) ([]*contact_role.Role, error) {
	return nil, c.Failure
}
