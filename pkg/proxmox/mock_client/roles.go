package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Roles(context.Context) ([]*proxmox.Role, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return []*proxmox.Role{}, nil
}
