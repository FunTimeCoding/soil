package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) User(
	_ context.Context,
	name string,
) (*proxmox.User, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return &proxmox.User{UserID: name}, nil
}
