package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) DeleteMachine(
	x context.Context,
	v *proxmox.VirtualMachine,
	options *proxmox.VirtualMachineDeleteOptions,
) (*proxmox.Task, error) {
	return v.Delete(x, options)
}
