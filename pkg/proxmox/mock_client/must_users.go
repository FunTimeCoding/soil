package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustUsers(x context.Context) []*proxmox.User {
	result, e := c.Users(x)
	errors.PanicOnError(e)

	return result
}
