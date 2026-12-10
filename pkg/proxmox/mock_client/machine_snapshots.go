package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MachineSnapshots(
	_ context.Context,
	v *proxmox.VirtualMachine,
) ([]*proxmox.VirtualMachineSnapshot, error) {
	return c.machineSnapshots[int(v.VMID)], nil
}
