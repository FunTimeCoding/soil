package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) StopContainer(
	x context.Context,
	v *proxmox.Container,
) (*proxmox.Task, error) {
	return v.Stop(x)
}
