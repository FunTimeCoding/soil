package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Networks(
	x context.Context,
	n *proxmox.Node,
) (proxmox.NodeNetworks, error) {
	return n.Networks(x)
}
