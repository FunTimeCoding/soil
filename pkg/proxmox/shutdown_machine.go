package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ShutdownMachine(
	x context.Context,
	v *proxmox.VirtualMachine,
) (*proxmox.Task, error) {
	return v.Shutdown(x)
}
