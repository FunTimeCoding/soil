package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Version(context.Context) (*proxmox.Version, error) {
	if c.failure != nil {
		return nil, c.failure
	}

	return c.version, nil
}
