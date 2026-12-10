package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Storages(
	x context.Context,
	n *proxmox.Node,
) (proxmox.Storages, error) {
	return n.Storages(x)
}
