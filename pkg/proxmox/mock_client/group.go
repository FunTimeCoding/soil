package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Group(
	_ context.Context,
	name string,
) (*proxmox.Group, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return &proxmox.Group{GroupID: name}, nil
}
