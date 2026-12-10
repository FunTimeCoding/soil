package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) UpdatesPending(
	_ context.Context,
	n *proxmox.Node,
) ([]*proxmox.APTUpdate, error) {
	return c.updatesPending[n.Name], nil
}
