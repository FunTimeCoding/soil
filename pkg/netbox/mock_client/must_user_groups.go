package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/user_group"
)

func (c *Client) MustUserGroups(x context.Context) []*user_group.Group {
	result, e := c.UserGroups(x)
	errors.PanicOnError(e)

	return result
}
