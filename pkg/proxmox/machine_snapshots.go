package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MachineSnapshots(
	x context.Context,
	v *proxmox.VirtualMachine,
) ([]*proxmox.VirtualMachineSnapshot, error) {
	return v.Snapshots(x)
}
