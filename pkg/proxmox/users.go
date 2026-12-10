package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Users(x context.Context) ([]*proxmox.User, error) {
	return c.client.Users(x)
}
