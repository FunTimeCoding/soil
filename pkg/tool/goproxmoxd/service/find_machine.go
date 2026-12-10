package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func findMachine(
	x context.Context,
	c face.ProxmoxClient,
	identifier int,
	nodeName string,
) (*proxmox.VirtualMachine, error) {
	if nodeName != "" {
		node, e := c.Node(x, nodeName)

		if e != nil {
			return nil, e
		}

		return c.Machine(x, node, identifier)
	}

	nodes, e := c.Nodes(x)

	if e != nil {
		return nil, e
	}

	for _, n := range nodes {
		node, f := c.Node(x, n.Node)

		if f != nil {
			continue
		}

		machines, g := c.Machines(x, node)

		if g != nil {
			continue
		}

		for _, listed := range machines {
			if int(listed.VMID) == identifier {
				return c.Machine(x, node, identifier)
			}
		}
	}

	return nil, not_found.New("machine", identifier)
}
