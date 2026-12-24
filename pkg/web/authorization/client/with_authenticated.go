package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

func (c *Client) WithAuthenticated(hook func(context.Context, *signed_user.User) error) *Client {
	c.authenticated = hook

	return c
}
