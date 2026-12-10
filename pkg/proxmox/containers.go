package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Containers(
	x context.Context,
	n *proxmox.Node,
) (proxmox.Containers, error) {
	return n.Containers(x)
}
