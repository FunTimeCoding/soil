package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Machines(
	x context.Context,
	n *proxmox.Node,
) (proxmox.VirtualMachines, error) {
	return n.VirtualMachines(x)
}
