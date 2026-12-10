package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/contact_role"
)

func (c *Client) MustContactRoles(x context.Context) []*contact_role.Role {
	result, e := c.ContactRoles(x)
	errors.PanicOnError(e)

	return result
}
