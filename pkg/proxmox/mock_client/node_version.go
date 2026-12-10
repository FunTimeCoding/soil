package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) NodeVersion(
	_ context.Context,
	_ *proxmox.Node,
) (*proxmox.Version, error) {
	return c.version, nil
}
