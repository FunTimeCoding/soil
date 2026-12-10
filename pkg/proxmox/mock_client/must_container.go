package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustContainer(
	x context.Context,
	n *proxmox.Node,
	identifier int,
) *proxmox.Container {
	result, e := c.Container(x, n, identifier)
	errors.PanicOnError(e)

	return result
}
