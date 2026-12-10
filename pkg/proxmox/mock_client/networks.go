package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Networks(
	_ context.Context,
	n *proxmox.Node,
) (proxmox.NodeNetworks, error) {
	return c.networks[n.Name], nil
}
