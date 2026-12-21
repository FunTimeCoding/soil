package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustContainers(
	x context.Context,
	n *proxmox.Node,
) proxmox.Containers {
	result, e := c.Containers(x, n)
	errors.Panic(e)

	return result
}
