package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Pool(
	_ context.Context,
	name string,
) (*proxmox.Pool, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return &proxmox.Pool{PoolID: name}, nil
}
