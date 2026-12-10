package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ResizeDisk(
	x context.Context,
	v *proxmox.VirtualMachine,
	disk string,
	size string,
) (*proxmox.Task, error) {
	return v.ResizeDisk(x, disk, size)
}
