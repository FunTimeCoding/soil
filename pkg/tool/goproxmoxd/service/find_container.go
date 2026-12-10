package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func findContainer(
	x context.Context,
	c face.ProxmoxClient,
	identifier int,
	nodeName string,
) (*proxmox.Container, error) {
	if nodeName != "" {
		node, e := c.Node(x, nodeName)

		if e != nil {
			return nil, e
		}

		return c.Container(x, node, identifier)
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

		containers, g := c.Containers(x, node)

		if g != nil {
			continue
		}

		for _, listed := range containers {
			if int(listed.VMID) == identifier {
				return c.Container(x, node, identifier)
			}
		}
	}

	return nil, not_found.New("container", identifier)
}
