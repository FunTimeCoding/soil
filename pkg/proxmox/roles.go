package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Roles(x context.Context) ([]*proxmox.Role, error) {
	return c.client.Roles(x)
}
