package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Groups(context.Context) (proxmox.Groups, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return proxmox.Groups{}, nil
}
