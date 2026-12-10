package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Users(context.Context) ([]*proxmox.User, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return []*proxmox.User{}, nil
}
