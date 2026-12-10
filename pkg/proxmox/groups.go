package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Groups(x context.Context) (proxmox.Groups, error) {
	return c.client.Groups(x)
}
