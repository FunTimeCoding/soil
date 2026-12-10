package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Version(x context.Context) (*proxmox.Version, error) {
	return c.client.Version(x)
}
