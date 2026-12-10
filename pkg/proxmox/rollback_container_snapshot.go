package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) RollbackContainerSnapshot(
	x context.Context,
	v *proxmox.Container,
	name string,
) (*proxmox.Task, error) {
	return v.Snapshot(name).Rollback(x, false)
}
