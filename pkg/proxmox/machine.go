package proxmox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/constant"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Machine(
	x context.Context,
	n *proxmox.Node,
	identifier int,
) (*proxmox.VirtualMachine, error) {
	result, e := n.VirtualMachine(x, identifier)

	if e != nil {
		return nil, notFound(e, constant.MachineKind, identifier)
	}

	return result, nil
}
