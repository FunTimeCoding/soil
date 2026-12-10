package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/user"
)

func (c *Client) MustUsers(x context.Context) []*user.User {
	result, e := c.Users(x)
	errors.PanicOnError(e)

	return result
}
