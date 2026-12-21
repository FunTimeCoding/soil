package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustGroup(
	x context.Context,
	name string,
) *proxmox.Group {
	result, e := c.Group(x, name)
	errors.Panic(e)

	return result
}
