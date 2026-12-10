package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) DeleteContainerSnapshot(
	x context.Context,
	v *proxmox.Container,
	name string,
) (*proxmox.Task, error) {
	return v.Snapshot(name).Delete(x)
}
