package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Domain(
	_ context.Context,
	name string,
) (*proxmox.Domain, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return &proxmox.Domain{Realm: name}, nil
}
