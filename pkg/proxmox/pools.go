package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Pools(x context.Context) ([]*proxmox.Pool, error) {
	return c.client.Pools(x)
}
