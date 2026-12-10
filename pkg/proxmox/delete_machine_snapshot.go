package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) DeleteMachineSnapshot(
	x context.Context,
	v *proxmox.VirtualMachine,
	name string,
) (*proxmox.Task, error) {
	return v.Snapshot(name).Delete(x)
}
