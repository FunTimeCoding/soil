package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Cluster(x context.Context) (*proxmox.Cluster, error) {
	return c.client.Cluster(x)
}
