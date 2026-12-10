package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) StartContainer(
	x context.Context,
	v *proxmox.Container,
) (*proxmox.Task, error) {
	return v.Start(x)
}
