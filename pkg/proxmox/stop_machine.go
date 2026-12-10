package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) StopMachine(
	x context.Context,
	v *proxmox.VirtualMachine,
) (*proxmox.Task, error) {
	return v.Stop(x)
}
