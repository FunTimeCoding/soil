package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) CreateContainerSnapshot(
	x context.Context,
	v *proxmox.Container,
	name string,
) (*proxmox.Task, error) {
	return v.NewSnapshot(x, name)
}
