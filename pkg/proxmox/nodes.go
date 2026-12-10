package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Nodes(x context.Context) (proxmox.NodeStatuses, error) {
	return c.client.Nodes(x)
}
