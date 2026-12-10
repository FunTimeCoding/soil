package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) StartMachine(
	x context.Context,
	v *proxmox.VirtualMachine,
) (*proxmox.Task, error) {
	return v.Start(x)
}
