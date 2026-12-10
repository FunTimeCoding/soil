package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Cluster(context.Context) (*proxmox.Cluster, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return &proxmox.Cluster{}, nil
}
