package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustRoles(x context.Context) []*proxmox.Role {
	result, e := c.Roles(x)
	errors.PanicOnError(e)

	return result
}
