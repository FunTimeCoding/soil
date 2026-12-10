package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustRole(
	x context.Context,
	name string,
) *proxmox.Permission {
	result, e := c.Role(x, name)
	errors.PanicOnError(e)

	return result
}
