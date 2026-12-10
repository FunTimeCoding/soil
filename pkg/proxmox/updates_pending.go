package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) UpdatesPending(
	x context.Context,
	n *proxmox.Node,
) ([]*proxmox.APTUpdate, error) {
	return n.APTUpdates(x)
}
