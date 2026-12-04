package client

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (c *Client) WithSignedIn(hook func(*signed_user.User) error) *Client {
	c.signedIn = hook

	return c
}
