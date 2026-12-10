package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Pools(context.Context) ([]*proxmox.Pool, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return []*proxmox.Pool{}, nil
}
