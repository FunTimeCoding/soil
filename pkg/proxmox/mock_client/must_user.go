package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustUser(
	x context.Context,
	name string,
) *proxmox.User {
	result, e := c.User(x, name)
	errors.Panic(e)

	return result
}
