package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/contact_group"
)

func (c *Client) MustContactGroups(x context.Context) []*contact_group.Group {
	result, e := c.ContactGroups(x)
	errors.PanicOnError(e)

	return result
}
