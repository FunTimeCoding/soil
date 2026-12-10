package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustMachines(
	x context.Context,
	n *proxmox.Node,
) proxmox.VirtualMachines {
	result, e := c.Machines(x, n)
	errors.PanicOnError(e)

	return result
}
