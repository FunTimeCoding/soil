package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) NodeVersion(
	x context.Context,
	n *proxmox.Node,
) (*proxmox.Version, error) {
	return n.Version(x)
}
