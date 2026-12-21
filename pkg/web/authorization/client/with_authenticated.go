package client

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (c *Client) WithAuthenticated(hook func(*signed_user.User) error) *Client {
	c.authenticated = hook

	return c
}
