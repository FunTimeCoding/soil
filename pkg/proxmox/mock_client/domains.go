package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Domains(context.Context) (proxmox.Domains, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return proxmox.Domains{}, nil
}
