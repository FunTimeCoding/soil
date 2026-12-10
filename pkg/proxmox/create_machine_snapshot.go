package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) CreateMachineSnapshot(
	x context.Context,
	v *proxmox.VirtualMachine,
	name string,
) (*proxmox.Task, error) {
	return v.NewSnapshot(x, name)
}
