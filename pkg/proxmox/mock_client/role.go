package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Role(
	_ context.Context,
	_ string,
) (*proxmox.Permission, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return &proxmox.Permission{}, nil
}
