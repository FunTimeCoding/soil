package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustMachine(
	x context.Context,
	n *proxmox.Node,
	identifier int,
) *proxmox.VirtualMachine {
	result, e := c.Machine(x, n, identifier)
	errors.PanicOnError(e)

	return result
}
