package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ContainerSnapshots(
	_ context.Context,
	v *proxmox.Container,
) ([]*proxmox.ContainerSnapshot, error) {
	return c.containerSnapshots[int(v.VMID)], nil
}
