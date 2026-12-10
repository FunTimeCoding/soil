package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Storages(
	_ context.Context,
	n *proxmox.Node,
) (proxmox.Storages, error) {
	return c.storages[n.Name], nil
}
