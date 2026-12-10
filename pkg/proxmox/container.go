package proxmox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/constant"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Container(
	x context.Context,
	n *proxmox.Node,
	identifier int,
) (*proxmox.Container, error) {
	result, e := n.Container(x, identifier)

	if e != nil {
		return nil, notFound(e, constant.ContainerKind, identifier)
	}

	return result, nil
}
