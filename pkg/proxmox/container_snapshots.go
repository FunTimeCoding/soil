package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ContainerSnapshots(
	x context.Context,
	v *proxmox.Container,
) ([]*proxmox.ContainerSnapshot, error) {
	return v.Snapshots(x)
}
