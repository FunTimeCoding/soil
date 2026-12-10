package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Domains(x context.Context) (proxmox.Domains, error) {
	return c.client.Domains(x)
}
