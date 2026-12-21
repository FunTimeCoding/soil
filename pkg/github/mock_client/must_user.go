package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/user"
)

func (c *Client) MustUser(x context.Context) *user.User {
	result, e := c.User(x)
	errors.Panic(e)

	return result
}
